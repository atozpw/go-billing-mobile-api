package response

import (
	"net/http"

	"github.com/atozpw/go-billing-mobile-api/models"
	"github.com/gin-gonic/gin"
)

func OK(c *gin.Context, message string, data any) {
	c.JSON(http.StatusOK, models.ResponseWithData{
		Code:    http.StatusOK,
		Message: message,
		Data:    data,
	})
}

func OKMessage(c *gin.Context, message string) {
	c.JSON(http.StatusOK, models.ResponseOnlyMessage{
		Code:    http.StatusOK,
		Message: message,
	})
}

func Error(c *gin.Context, status int, message string) {
	c.JSON(status, models.ResponseOnlyMessage{
		Code:    status,
		Message: message,
	})
}

func ErrorWithData(c *gin.Context, status int, message string, data any) {
	c.JSON(status, models.ResponseWithData{
		Code:    status,
		Message: message,
		Data:    data,
	})
}

func AbortError(c *gin.Context, status int, message string) {
	c.AbortWithStatusJSON(status, models.ResponseOnlyMessage{
		Code:    status,
		Message: message,
	})
}

func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

func NotFound(c *gin.Context, message string) {
	Error(c, http.StatusNotFound, message)
}

func NotFoundData(c *gin.Context) {
	ErrorWithData(c, http.StatusNotFound, "Data tidak ditemukan", []int{})
}

func Conflict(c *gin.Context, message string) {
	Error(c, http.StatusConflict, message)
}

func InternalError(c *gin.Context, message string) {
	Error(c, http.StatusInternalServerError, message)
}

func BadGateway(c *gin.Context, message string) {
	Error(c, http.StatusBadGateway, message)
}
