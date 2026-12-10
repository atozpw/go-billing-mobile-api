package exceptions

import (
	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/gin-gonic/gin"
)

func RouteException(c *gin.Context) {
	response.NotFound(c, "Resource tidak ditemukan")
}
