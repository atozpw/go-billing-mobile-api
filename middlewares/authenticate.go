package middlewares

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/atozpw/go-billing-mobile-api/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const authUserContextKey = "authUser"

type UserLookup interface {
	FindByID(ctx context.Context, karID string) (models.User, error)
}

func NewAuth(users UserLookup, secretKey string) gin.HandlerFunc {
	secret := []byte(secretKey)

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if !strings.HasPrefix(authHeader, "Bearer ") {
			response.AbortError(c, http.StatusUnauthorized, "Request tidak valid")
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
		if tokenString == "" {
			response.AbortError(c, http.StatusUnauthorized, "Request tidak valid")
			return
		}

		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			return secret, nil
		})
		if err != nil {
			message := "Token tidak valid"
			if errors.Is(err, jwt.ErrTokenExpired) {
				message = "Token kedaluwarsa"
			}
			response.AbortError(c, http.StatusUnauthorized, message)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok || !token.Valid {
			response.AbortError(c, http.StatusUnauthorized, "Token tidak valid")
			return
		}

		sub, ok := claims["sub"].(string)
		if !ok || sub == "" {
			response.AbortError(c, http.StatusUnauthorized, "Token tidak valid")
			return
		}

		client, err := users.FindByID(c.Request.Context(), sub)
		if err != nil {
			response.AbortError(c, http.StatusInternalServerError, "Terjadi kesalahan saat memverifikasi pengguna")
			return
		}
		if client.KarId == "" {
			response.AbortError(c, http.StatusUnauthorized, "Token tidak terdaftar pada Pengguna")
			return
		}

		c.Set(authUserContextKey, client)
		c.Next()
	}
}

func CurrentUser(c *gin.Context) (models.User, bool) {
	val, exists := c.Get(authUserContextKey)
	if !exists {
		return models.User{}, false
	}
	user, ok := val.(models.User)
	return user, ok
}

func CurrentUserID(c *gin.Context) string {
	user, ok := CurrentUser(c)
	if !ok {
		return ""
	}
	return user.KarId
}
