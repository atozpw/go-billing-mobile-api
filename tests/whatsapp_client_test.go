package tests

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/whatsapp"
)

func TestFormatPaymentMessage(t *testing.T) {
	msg := whatsapp.FormatPaymentMessage(whatsapp.PaymentMessage{
		CustomerNo:   "000123",
		CustomerName: "Budi",
		BillPeriod:   "Januari 2025: Rp50,000\n",
		TrxDate:      "10 Februari 2025",
		TrxAmount:    "53,000",
		Fee:          "3,000",
	})

	for _, want := range []string{
		"Pelanggan Yth.",
		"10 Februari 2025",
		"000123",
		"Budi",
		"Januari 2025: Rp50,000",
		"Biaya Layanan: Rp3,000",
		"Total Pembayaran: Rp53,000",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected message to contain %q, got:\n%s", want, msg)
		}
	}
}

func TestClientSendTextAndFile(t *testing.T) {
	var gotPath, gotNumber, gotMessage, gotFile, gotFilename, gotURL, gotCaption string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("failed parsing multipart form: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		gotNumber = r.FormValue("number")
		gotMessage = r.FormValue("message")
		gotFile = r.FormValue("file")
		gotFilename = r.FormValue("filename")
		gotURL = r.FormValue("url")
		gotCaption = r.FormValue("caption")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer srv.Close()

	client := whatsapp.NewClient(srv.URL)
	if err := client.SendText(context.Background(), "628123", "Halo"); err != nil {
		t.Fatalf("SendText failed: %v", err)
	}
	if gotPath != "/send-text" || gotNumber != "628123" || gotMessage != "Halo" {
		t.Fatalf("unexpected text request: path=%q number=%q message=%q", gotPath, gotNumber, gotMessage)
	}

	if err := client.SendFileFromURL(context.Background(), "628123", "https://example.com/INV-1.pdf", "INV-1.pdf", "Bukti bayar PDF"); err != nil {
		t.Fatalf("SendFileFromURL failed: %v", err)
	}
	if gotPath != "/send-file-from-url" || gotFile != "https://example.com/INV-1.pdf" || gotFilename != "INV-1.pdf" || gotCaption != "Bukti bayar PDF" {
		t.Fatalf("unexpected file request: path=%q file=%q filename=%q caption=%q", gotPath, gotFile, gotFilename, gotCaption)
	}

	if err := client.SendImageFromURL(context.Background(), "628123", "https://example.com/INV-1.jpg", "Bukti bayar"); err != nil {
		t.Fatalf("SendImageFromURL failed: %v", err)
	}
	if gotPath != "/send-image-from-url" || gotNumber != "628123" || gotURL != "https://example.com/INV-1.jpg" || gotCaption != "Bukti bayar" {
		t.Fatalf("unexpected image request: path=%q number=%q url=%q caption=%q", gotPath, gotNumber, gotURL, gotCaption)
	}
}

func TestClientHandlesGatewayErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("gateway down"))
	}))
	defer srv.Close()

	client := whatsapp.NewClient(srv.URL)
	if err := client.SendText(context.Background(), "628123", "Halo"); err == nil {
		t.Fatalf("expected error on 502 response")
	}

	emptyClient := whatsapp.NewClient("")
	if err := emptyClient.SendText(context.Background(), "628123", "Halo"); err == nil {
		t.Fatalf("expected error when baseURL is empty")
	}
}
