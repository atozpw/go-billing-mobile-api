package handler

import (
	"errors"

	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/atozpw/go-billing-mobile-api/internal/service"
	"github.com/atozpw/go-billing-mobile-api/middlewares"
	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

type paymentStoreRequest struct {
	Id     string
	Amount string
	Fee    string
	Total  string
	Paid   string
	Change string
	Bills  []repository.StorePaymentBill
}

func (h *PaymentHandler) Index(c *gin.Context) {
	payments, err := h.paymentService.List(c.Request.Context(), c.Query("date"), middlewares.CurrentUserID(c))
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil data pembayaran")
		return
	}
	if len(payments) == 0 {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Data Pembayaran", payments)
}

func (h *PaymentHandler) Find(c *gin.Context) {
	payment, found, err := h.paymentService.Detail(c.Request.Context(), c.Param("id"), middlewares.CurrentUserID(c))
	if err != nil {
		response.InternalError(c, "Terjadi kesalahan saat mengambil data pembayaran")
		return
	}
	if !found {
		response.NotFoundData(c)
		return
	}

	response.OK(c, "Data Pembayaran", payment)
}

func (h *PaymentHandler) Store(c *gin.Context) {
	var body paymentStoreRequest
	if err := c.ShouldBind(&body); err != nil {
		response.BadRequest(c, "Gagal memuat Request Body")
		return
	}
	if body.Id == "" || len(body.Bills) == 0 {
		response.BadRequest(c, "ID transaksi dan daftar tagihan harus diisi")
		return
	}

	err := h.paymentService.Pay(c.Request.Context(), service.PayInput{
		TrxID:    body.Id,
		Cashier:  middlewares.CurrentUserID(c),
		ClientIP: c.ClientIP(),
		Amount:   body.Amount,
		Fee:      body.Fee,
		Total:    body.Total,
		Bills:    body.Bills,
	})
	if err != nil {
		if errors.Is(err, repository.ErrBillUnavailable) {
			response.Conflict(c, "Tagihan tidak ditemukan atau sudah dibayar")
			return
		}
		response.InternalError(c, "Terjadi kesalahan saat menyimpan Pembayaran")
		return
	}

	response.OK(c, "Pembayaran sukses", body.Bills)
}
