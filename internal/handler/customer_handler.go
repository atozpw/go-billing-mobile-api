package handler

import (
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/gin-gonic/gin"
)

type CustomerHandler struct {
	repo *repository.CustomerRepository
}

func NewCustomerHandler(repo *repository.CustomerRepository) *CustomerHandler {
	return &CustomerHandler{repo: repo}
}

func (h *CustomerHandler) Index(c *gin.Context) {
	keyword := c.Query("search")
	if len(keyword) < 3 {
		response.BadRequest(c, "Parameter kurang dari 3 digit")
		return
	}

	customers, err := h.repo.Search(c.Request.Context(), keyword)
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil data pelanggan")
		return
	}
	if len(customers) == 0 {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Data Pelanggan", customers)
}

func (h *CustomerHandler) Find(c *gin.Context) {
	customer, found, err := h.repo.FindByNo(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil detail pelanggan")
		return
	}
	if !found {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Data Pelanggan", customer)
}

func (h *CustomerHandler) Bills(c *gin.Context) {
	bills, err := h.repo.FindUnpaidBills(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil tagihan pelanggan")
		return
	}
	if len(bills) == 0 {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Data Tagihan", bills)
}
