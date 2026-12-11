package tests

import (
	"bytes"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/atozpw/go-billing-mobile-api/internal/receipt"
)

func TestResolveProfile(t *testing.T) {
	if p := receipt.ResolveProfile(""); p.Name != receipt.DefaultProfileName {
		t.Fatalf("expected default profile %q, got %+v", receipt.DefaultProfileName, p)
	}
	if p := receipt.ResolveProfile("unknown_profile"); p.Name != receipt.DefaultProfileName {
		t.Fatalf("expected fallback to default profile, got %q", p.Name)
	}
	if p := receipt.ResolveProfile("tirta_ogan"); p.Name != "tirta_ogan" {
		t.Fatalf("unexpected tirta_ogan profile: %+v", p)
	}
	if p := receipt.ResolveProfile("tirta_deli"); p.Name != "tirta_deli" {
		t.Fatalf("unexpected tirta_deli profile: %+v", p)
	}
	if p := receipt.ResolveProfile("pesawaran_small_pdf"); p.Name != "pesawaran" {
		t.Fatalf("expected legacy suffix _small_pdf to resolve to pesawaran, got %+v", p)
	}
	if p := receipt.ResolveProfile("tirta_deli_small_image"); p.Name != "tirta_deli" {
		t.Fatalf("expected legacy suffix _small_image to resolve to tirta_deli, got %+v", p)
	}
}

func TestRenderReceipts(t *testing.T) {
	repoRoot := filepath.Join("..")
	outDir := t.TempDir()

	payment := receipt.PaymentHeader{
		ByrNo:     "TRX-001",
		ByrTgl:    "2025-02-10 10:00:00",
		KarNama:   "Kasir Test",
		PelNo:     "000123",
		PelNama:   "Budi Santoso",
		PelAlamat: "Jl. Merdeka No. 1",
		RekGol:    "2A",
		ByrAdm:    "3000",
	}
	bills := []receipt.PaymentBillItem{
		{
			RekThn:      "2025",
			RekBln:      "Januari",
			RekStanlalu: "100",
			RekStankini: "120",
			RekPakai:    "20",
			RekUangair:  "50000",
			RekBeban:    "5000",
			RekDenda:    "0",
			RekMaterai:  "0",
			RekTotal:    "55000",
		},
	}

	t.Run("Small JPEG (Pesawaran)", func(t *testing.T) {
		profile := receipt.ResolveProfile("pesawaran")
		profile.LogoPath = filepath.Join(repoRoot, profile.LogoPath)
		outPath := filepath.Join(outDir, "INV-TRX-001.jpg")

		if err := receipt.RenderSmallJPEG(profile, payment, bills, outPath); err != nil {
			t.Fatalf("RenderSmallJPEG failed: %v", err)
		}

		f, err := os.Open(outPath)
		if err != nil {
			t.Fatalf("failed opening output JPEG: %v", err)
		}
		defer f.Close()

		img, err := jpeg.Decode(f)
		if err != nil {
			t.Fatalf("output is not a valid JPEG: %v", err)
		}
		if img.Bounds().Dx() <= 0 || img.Bounds().Dy() <= 0 {
			t.Fatalf("invalid JPEG dimensions: %v", img.Bounds())
		}
	})

	t.Run("Small PDF (Pesawaran)", func(t *testing.T) {
		profile := receipt.ResolveProfile("pesawaran")
		profile.LogoPath = filepath.Join(repoRoot, profile.LogoPath)
		outPath := filepath.Join(outDir, "INV-TRX-001.pdf")

		if err := receipt.RenderSmallPDF(profile, payment, bills, outPath); err != nil {
			t.Fatalf("RenderSmallPDF failed: %v", err)
		}

		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("failed reading output PDF: %v", err)
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			t.Fatalf("output does not have PDF magic header")
		}
	})

	t.Run("Generate both PDF and JPG simultaneously", func(t *testing.T) {
		bothDir := t.TempDir()

		smallProfile := receipt.ResolveProfile("tirta_ogan")
		smallProfile.LogoPath = filepath.Join(repoRoot, smallProfile.LogoPath)
		if err := receipt.RenderSmallAllFormats(smallProfile, payment, bills, bothDir, "TRX-BOTH"); err != nil {
			t.Fatalf("RenderSmallAllFormats failed: %v", err)
		}
		for _, ext := range []string{".pdf", ".jpg"} {
			if _, err := os.Stat(filepath.Join(bothDir, "INV-TRX-BOTH"+ext)); err != nil {
				t.Fatalf("expected small %s file to exist: %v", ext, err)
			}
		}
	})
}
