package middlewares

import (
	"net/http"
	"time"

	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/gin-contrib/timeout"
	"github.com/gin-gonic/gin"
)

func Timeout() gin.HandlerFunc {
	return timeout.New(
		timeout.WithTimeout(65*time.Second),
		timeout.WithHandler(func(c *gin.Context) {
			c.Next()
		}),
		timeout.WithResponse(TimeoutResponse),
	)
}

func TimeoutResponse(c *gin.Context) {
	response.Error(c, http.StatusRequestTimeout, "Request timeout")
}
