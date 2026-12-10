package service

import (
	"context"
	"errors"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/receipt"
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
)

type fakeReceiptStore struct {
	customer repository.ReceiptCustomerSummary
	found    bool
	bills    []repository.ReceiptBillSummary
	fee      string
}

func (f *fakeReceiptStore) FindCustomerSummary(_ context.Context, _ string) (repository.ReceiptCustomerSummary, bool, error) {
	return f.customer, f.found, nil
}

func (f *fakeReceiptStore) FindBillSummaries(_ context.Context, _ string) ([]repository.ReceiptBillSummary, error) {
	return f.bills, nil
}

func (f *fakeReceiptStore) FindServiceFee(_ context.Context, _ string) (string, error) {
	return f.fee, nil
}

type fakeWASender struct {
	sentTexts []string
	sentFiles []string
	textErr   error
}

func (f *fakeWASender) SendText(_ context.Context, _, message string) error {
	if f.textErr != nil {
		return f.textErr
	}
	f.sentTexts = append(f.sentTexts, message)
	return nil
}

func (f *fakeWASender) SendFileFromURL(_ context.Context, _, fileURL, _ string) error {
	f.sentFiles = append(f.sentFiles, fileURL)
	return nil
}

func TestReceiptServiceSendToWhatsapp(t *testing.T) {
	store := &fakeReceiptStore{
		found: true,
		customer: repository.ReceiptCustomerSummary{
			PelNo:    "000123",
			PelNama:  "Budi",
			ByrTgl:   "10 Februari 2025",
			ByrTotal: "50000",
		},
		bills: []repository.ReceiptBillSummary{
			{RekNomor: "REK-1", RekPeriod: "Januari 2025", ByrTotal: "50000"},
		},
		fee: "3000",
	}

	t.Run("small jpeg profile sends single jpg file", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := NewReceiptService(store, wa, receipt.ResolveProfile("pesawaran_small_image"), "https://cdn.example.com/storage")
		svc.sendDelay = 0

		if err := svc.SendToWhatsapp(context.Background(), "628123", "TRX-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wa.sentTexts) != 1 || len(wa.sentFiles) != 1 {
			t.Fatalf("expected 1 text and 1 file, got texts=%d files=%d", len(wa.sentTexts), len(wa.sentFiles))
		}
		if wa.sentFiles[0] != "https://cdn.example.com/storage/INV-TRX-1.jpg" {
			t.Fatalf("unexpected file url: %q", wa.sentFiles[0])
		}
	})

	t.Run("landscape pdf profile sends per-bill pdf", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := NewReceiptService(store, wa, receipt.ResolveProfile("tirta_deli_pdf"), "https://cdn.example.com/storage")
		svc.sendDelay = 0

		if err := svc.SendToWhatsapp(context.Background(), "628123", "TRX-1"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wa.sentFiles) != 1 || wa.sentFiles[0] != "https://cdn.example.com/storage/INV-REK-1.pdf" {
			t.Fatalf("unexpected file urls: %v", wa.sentFiles)
		}
	})

	t.Run("not found", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := NewReceiptService(&fakeReceiptStore{found: false}, wa, receipt.ResolveProfile(""), "")
		svc.sendDelay = 0

		if err := svc.SendToWhatsapp(context.Background(), "628123", "MISSING"); !errors.Is(err, ErrPaymentNotFound) {
			t.Fatalf("expected ErrPaymentNotFound, got %v", err)
		}
	})
}
