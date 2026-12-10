package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/atozpw/go-billing-mobile-api/internal/response"
	"github.com/atozpw/go-billing-mobile-api/internal/service"
	"github.com/gin-gonic/gin"
)

type ReceiptHandler struct {
	receiptService *service.ReceiptService
}

func NewReceiptHandler(receiptService *service.ReceiptService) *ReceiptHandler {
	return &ReceiptHandler{receiptService: receiptService}
}

type receiptWhatsappRequest struct {
	Number string
	TrxId  string
	Format string
}

func (h *ReceiptHandler) SendToWhatsapp(c *gin.Context) {
	var body receiptWhatsappRequest
	if err := c.ShouldBind(&body); err != nil {
		response.BadRequest(c, "Gagal memuat Request Body")
		return
	}
	if body.Number == "" || body.TrxId == "" {
		response.BadRequest(c, "Nomor WhatsApp dan ID transaksi harus diisi")
		return
	}

	err := h.receiptService.SendToWhatsapp(c.Request.Context(), body.Number, body.TrxId, body.Format)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidReceiptFormat):
			response.BadRequest(c, "Format tidak valid, gunakan pdf atau jpg")
		case errors.Is(err, service.ErrPaymentNotFound):
			response.NotFound(c, "Data pembayaran tidak ditemukan")
		case errors.Is(err, service.ErrWhatsappTextDelivery):
			fmt.Fprintf(gin.DefaultWriter, "[ReceiptHandler] Error sending text (trxId=%s): %v\n", body.TrxId, err)
			response.BadGateway(c, "Gagal mengirim pesan WhatsApp")
		case errors.Is(err, service.ErrWhatsappFileDelivery):
			fmt.Fprintf(gin.DefaultWriter, "[ReceiptHandler] Error sending file (trxId=%s): %v\n", body.TrxId, err)
			response.BadGateway(c, "Gagal mengirim file bukti pembayaran ke WhatsApp")
		case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
			response.Error(c, http.StatusRequestTimeout, "Request dibatalkan atau timeout")
		default:
			response.InternalError(c, "Terjadi kesalahan saat memproses pengiriman bukti pembayaran")
		}
		return
	}

	response.OKMessage(c, "Bukti pembayaran berhasil terkirim")
}
