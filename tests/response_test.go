package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/atozpw/go-billing-mobile-api/models"
	"github.com/gin-gonic/gin"
)

func TestResponseHelpers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("OK", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		response.OK(c, "Berhasil", map[string]string{"id": "1"})

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", w.Code)
		}
		var body models.ResponseWithData
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed unmarshaling body: %v", err)
		}
		if body.Code != http.StatusOK || body.Message != "Berhasil" {
			t.Fatalf("unexpected response body: %+v", body)
		}
	})

	t.Run("NotFoundData returns empty array", func(t *testing.T) {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)

		response.NotFoundData(c)

		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", w.Code)
		}
		var raw map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
			t.Fatalf("failed unmarshaling body: %v", err)
		}
		items, ok := raw["data"].([]any)
		if !ok || len(items) != 0 {
			t.Fatalf("expected empty JSON array for data, got %#v", raw["data"])
		}
	})
}
