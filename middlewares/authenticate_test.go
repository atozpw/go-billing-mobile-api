package middlewares

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/atozpw/go-billing-mobile-api/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type stubUserLookup struct {
	user models.User
	err  error
}

func (s stubUserLookup) FindByID(_ context.Context, _ string) (models.User, error) {
	return s.user, s.err
}

func TestAuthMiddlewareRejectsInvalidTokensWithoutPanic(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"

	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user-1",
		"exp": time.Now().Add(-time.Hour).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed signing expired token: %v", err)
	}

	wrongSecretToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user-1",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("other-secret"))
	if err != nil {
		t.Fatalf("failed signing token with wrong secret: %v", err)
	}

	missingSubToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed signing token without sub: %v", err)
	}

	validToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user-1",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed signing valid token: %v", err)
	}

	tests := []struct {
		name            string
		lookup          UserLookup
		authHeader      string
		expectedCode    int
		expectedMessage string
	}{
		{
			name:            "missing authorization header",
			lookup:          stubUserLookup{},
			authHeader:      "",
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Request tidak valid",
		},
		{
			name:            "missing bearer prefix",
			lookup:          stubUserLookup{},
			authHeader:      "some-token",
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Request tidak valid",
		},
		{
			name:            "empty bearer token",
			lookup:          stubUserLookup{},
			authHeader:      "Bearer ",
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Request tidak valid",
		},
		{
			name:            "malformed jwt token",
			lookup:          stubUserLookup{},
			authHeader:      "Bearer not-a-jwt",
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Token tidak valid",
		},
		{
			name:            "expired jwt token",
			lookup:          stubUserLookup{},
			authHeader:      "Bearer " + expiredToken,
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Token kedaluwarsa",
		},
		{
			name:            "wrong signing secret",
			lookup:          stubUserLookup{},
			authHeader:      "Bearer " + wrongSecretToken,
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Token tidak valid",
		},
		{
			name:            "missing sub claim",
			lookup:          stubUserLookup{},
			authHeader:      "Bearer " + missingSubToken,
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Token tidak valid",
		},
		{
			name:            "user not registered",
			lookup:          stubUserLookup{user: models.User{}},
			authHeader:      "Bearer " + validToken,
			expectedCode:    http.StatusUnauthorized,
			expectedMessage: "Token tidak terdaftar pada Pengguna",
		},
		{
			name:            "database error",
			lookup:          stubUserLookup{err: errors.New("db down")},
			authHeader:      "Bearer " + validToken,
			expectedCode:    http.StatusInternalServerError,
			expectedMessage: "Terjadi kesalahan saat memverifikasi pengguna",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			nextCalled := false
			r := gin.New()
			r.GET("/protected", NewAuth(tc.lookup, secret), func(c *gin.Context) {
				nextCalled = true
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if nextCalled {
				t.Fatalf("expected next handler not to be called")
			}
			if w.Code != tc.expectedCode {
				t.Fatalf("expected HTTP %d, got %d", tc.expectedCode, w.Code)
			}

			var resp models.ResponseOnlyMessage
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("failed decoding response: %v", err)
			}
			if resp.Message != tc.expectedMessage {
				t.Fatalf("expected message %q, got %q", tc.expectedMessage, resp.Message)
			}
		})
	}
}

func TestAuthMiddlewareAllowsValidUserAndSetsContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const secret = "test-secret"

	expectedUser := models.User{KarId: "kasir-01", KarNama: "Budi", KpKet: "Pusat"}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": expectedUser.KarId,
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("failed signing token: %v", err)
	}

	var gotUser models.User
	var gotOK bool
	r := gin.New()
	r.GET("/protected", NewAuth(stubUserLookup{user: expectedUser}, secret), func(c *gin.Context) {
		gotUser, gotOK = CurrentUser(c)
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", w.Code)
	}
	if !gotOK || gotUser != expectedUser {
		t.Fatalf("expected context user %+v, got %+v (ok=%v)", expectedUser, gotUser, gotOK)
	}
}

func TestCurrentUserHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	if _, ok := CurrentUser(c); ok {
		t.Fatalf("expected no user on fresh context")
	}
	if id := CurrentUserID(c); id != "" {
		t.Fatalf("expected empty user ID on fresh context, got %q", id)
	}

	expected := models.User{KarId: "kasir-01", KarNama: "Budi", KpKet: "Pusat"}
	c.Set(authUserContextKey, expected)

	got, ok := CurrentUser(c)
	if !ok {
		t.Fatalf("expected user to exist in context")
	}
	if got != expected {
		t.Fatalf("expected %+v, got %+v", expected, got)
	}
	if id := CurrentUserID(c); id != "kasir-01" {
		t.Fatalf("expected kasir-01, got %q", id)
	}
}
