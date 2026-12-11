package tests

import (
	"context"
	"errors"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/receipt"
	"github.com/atozpw/go-billing-mobile-api/internal/repository"
	"github.com/atozpw/go-billing-mobile-api/internal/service"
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
	sentTexts    []string
	sentFiles    []string
	sentImages   []string
	sentCaptions []string
	textErr      error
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

func (f *fakeWASender) SendImageFromURL(_ context.Context, _, imageURL, caption string) error {
	f.sentImages = append(f.sentImages, imageURL)
	f.sentCaptions = append(f.sentCaptions, caption)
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

	t.Run("default empty format sends single jpg image with caption", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := service.NewReceiptService(store, wa, receipt.ResolveProfile("pesawaran_small"), "https://cdn.example.com/storage").WithSendDelay(0)

		if err := svc.SendToWhatsapp(context.Background(), "628123", "TRX-1", ""); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wa.sentTexts) != 0 || len(wa.sentFiles) != 0 || len(wa.sentImages) != 1 {
			t.Fatalf("expected 1 image only, got texts=%d files=%d images=%d", len(wa.sentTexts), len(wa.sentFiles), len(wa.sentImages))
		}
		if wa.sentImages[0] != "https://cdn.example.com/storage/INV-TRX-1.jpg" {
			t.Fatalf("unexpected image url: %q", wa.sentImages[0])
		}
		if len(wa.sentCaptions) != 1 || wa.sentCaptions[0] == "" {
			t.Fatalf("expected non-empty caption")
		}
	})

	t.Run("explicit pdf format sends text and single pdf", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := service.NewReceiptService(store, wa, receipt.ResolveProfile("pesawaran_small"), "https://cdn.example.com/storage").WithSendDelay(0)

		if err := svc.SendToWhatsapp(context.Background(), "628123", "TRX-1", "pdf"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wa.sentTexts) != 1 || len(wa.sentFiles) != 1 {
			t.Fatalf("expected 1 text and 1 file, got texts=%d files=%d", len(wa.sentTexts), len(wa.sentFiles))
		}
		if wa.sentFiles[0] != "https://cdn.example.com/storage/INV-TRX-1.pdf" {
			t.Fatalf("unexpected file url: %q", wa.sentFiles[0])
		}
	})

	t.Run("landscape layout with pdf format sends per-bill pdf", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := service.NewReceiptService(store, wa, receipt.ResolveProfile("tirta_deli"), "https://cdn.example.com/storage").WithSendDelay(0)

		if err := svc.SendToWhatsapp(context.Background(), "628123", "TRX-1", "pdf"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wa.sentTexts) != 1 || len(wa.sentFiles) != 1 || wa.sentFiles[0] != "https://cdn.example.com/storage/INV-REK-1.pdf" {
			t.Fatalf("unexpected text/file sends: texts=%d files=%v", len(wa.sentTexts), wa.sentFiles)
		}
	})

	t.Run("landscape layout with default jpg format sends per-bill jpg with caption", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := service.NewReceiptService(store, wa, receipt.ResolveProfile("tirta_deli"), "https://cdn.example.com/storage").WithSendDelay(0)

		if err := svc.SendToWhatsapp(context.Background(), "628123", "TRX-1", "jpg"); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(wa.sentTexts) != 0 || len(wa.sentImages) != 1 || wa.sentImages[0] != "https://cdn.example.com/storage/INV-REK-1.jpg" {
			t.Fatalf("unexpected landscape image sends: texts=%d images=%v", len(wa.sentTexts), wa.sentImages)
		}
		if len(wa.sentCaptions) != 1 || wa.sentCaptions[0] == "" {
			t.Fatalf("expected caption on first landscape image")
		}
	})

	t.Run("invalid format returns ErrInvalidReceiptFormat", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := service.NewReceiptService(store, wa, receipt.ResolveProfile(""), "").WithSendDelay(0)

		if err := svc.SendToWhatsapp(context.Background(), "628123", "TRX-1", "png"); !errors.Is(err, service.ErrInvalidReceiptFormat) {
			t.Fatalf("expected ErrInvalidReceiptFormat, got %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		wa := &fakeWASender{}
		svc := service.NewReceiptService(&fakeReceiptStore{found: false}, wa, receipt.ResolveProfile(""), "").WithSendDelay(0)

		if err := svc.SendToWhatsapp(context.Background(), "628123", "MISSING", ""); !errors.Is(err, service.ErrPaymentNotFound) {
			t.Fatalf("expected ErrPaymentNotFound, got %v", err)
		}
	})
}
