package tests

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/handler"
	"github.com/atozpw/go-billing-mobile-api/internal/receipt"
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/service"
	"github.com/gin-gonic/gin"
)

type stubHandlerReceiptStore struct{}

func (stubHandlerReceiptStore) FindCustomerSummary(_ context.Context, _ string) (repository.ReceiptCustomerSummary, bool, error) {
	return repository.ReceiptCustomerSummary{
		PelNo:    "000123",
		PelNama:  "Budi",
		ByrTgl:   "10 Februari 2025",
		ByrTotal: "50000",
	}, true, nil
}

func (stubHandlerReceiptStore) FindBillSummaries(_ context.Context, _ string) ([]repository.ReceiptBillSummary, error) {
	return []repository.ReceiptBillSummary{
		{RekNomor: "REK-1", RekPeriod: "Januari 2025", ByrTotal: "50000"},
	}, nil
}

func (stubHandlerReceiptStore) FindServiceFee(_ context.Context, _ string) (string, error) {
	return "3000", nil
}

type stubHandlerWASender struct {
	images []string
	files  []string
}

func (s *stubHandlerWASender) SendText(_ context.Context, _, _ string) error { return nil }
func (s *stubHandlerWASender) SendFileFromURL(_ context.Context, _, fileURL, _ string) error {
	s.files = append(s.files, fileURL)
	return nil
}
func (s *stubHandlerWASender) SendImageFromURL(_ context.Context, _, imageURL, _ string) error {
	s.images = append(s.images, imageURL)
	return nil
}

func TestReceiptHandlerFormatSelection(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("defaults to jpg when format omitted", func(t *testing.T) {
		wa := &stubHandlerWASender{}
		svc := service.NewReceiptService(stubHandlerReceiptStore{}, wa, receipt.ResolveProfile("pesawaran_small"), "https://cdn.example.com").WithSendDelay(0)
		h := handler.NewReceiptHandler(svc)

		r := gin.New()
		r.POST("/receipt/whatsapp", h.SendToWhatsapp)

		req := httptest.NewRequest(http.MethodPost, "/receipt/whatsapp", bytes.NewBufferString(`{"number":"628123","trxId":"TRX-1"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
		}
		if len(wa.images) != 1 || wa.images[0] != "https://cdn.example.com/INV-TRX-1.jpg" {
			t.Fatalf("expected jpg image sent, got images=%v files=%v", wa.images, wa.files)
		}
	})

	t.Run("rejects invalid format with 400", func(t *testing.T) {
		wa := &stubHandlerWASender{}
		svc := service.NewReceiptService(stubHandlerReceiptStore{}, wa, receipt.ResolveProfile("pesawaran_small"), "https://cdn.example.com").WithSendDelay(0)
		h := handler.NewReceiptHandler(svc)

		r := gin.New()
		r.POST("/receipt/whatsapp", h.SendToWhatsapp)

		req := httptest.NewRequest(http.MethodPost, "/receipt/whatsapp", bytes.NewBufferString(`{"number":"628123","trxId":"TRX-1","format":"doc"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
		}
	})
}
