package handler

import (
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/atozpw/go-billing-mobile-api/middlewares"
	"github.com/gin-gonic/gin"
)

type ReportHandler struct {
	repo *repository.ReportRepository
}

func NewReportHandler(repo *repository.ReportRepository) *ReportHandler {
	return &ReportHandler{repo: repo}
}

func (h *ReportHandler) Index(c *gin.Context) {
	reports, err := h.repo.FindByDateAndCashier(c.Request.Context(), c.Query("date"), middlewares.CurrentUserID(c))
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil data penerimaan")
		return
	}
	if len(reports) == 0 {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Data Penerimaan", reports)
}
