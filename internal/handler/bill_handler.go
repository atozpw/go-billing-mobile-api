package handler

import (
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/gin-gonic/gin"
)

type BillHandler struct {
	repo *repository.BillRepository
}

func NewBillHandler(repo *repository.BillRepository) *BillHandler {
	return &BillHandler{repo: repo}
}

func (h *BillHandler) Index(c *gin.Context) {
	bills, err := h.repo.FindUnpaidByCustomer(c.Request.Context(), c.Query("customerNo"))
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil data tagihan")
		return
	}
	if len(bills) == 0 {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Data Tagihan", bills)
}

func (h *BillHandler) Find(c *gin.Context) {
	bill, found, err := h.repo.FindUnpaidByID(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil detail tagihan")
		return
	}
	if !found {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Detail Tagihan", bill)
}
