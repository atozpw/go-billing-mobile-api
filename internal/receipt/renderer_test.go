package receipt

import (
	"bytes"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveProfile(t *testing.T) {
	if p := ResolveProfile(""); p.Name != DefaultProfileName || p.Format != FormatJPEG {
		t.Fatalf("expected default profile %q (jpg), got %+v", DefaultProfileName, p)
	}
	if p := ResolveProfile("unknown_profile"); p.Name != DefaultProfileName {
		t.Fatalf("expected fallback to default profile, got %q", p.Name)
	}
	if p := ResolveProfile("tirta_deli_pdf"); p.Layout != LayoutLandscapeSingle || p.FileExtension() != ".pdf" {
		t.Fatalf("unexpected tirta_deli_pdf profile: %+v", p)
	}
	if p := ResolveProfile("pesawaran_small_pdf"); p.Layout != LayoutSmallMulti || p.FileExtension() != ".pdf" {
		t.Fatalf("unexpected pesawaran_small_pdf profile: %+v", p)
	}
	if p := ResolveProfileWithFormat("pesawaran_small_pdf", "image"); p.Format != FormatJPEG || p.FileExtension() != ".jpg" {
		t.Fatalf("expected format override to jpg, got %+v", p)
	}
	if p := ResolveProfileWithFormat("tirta_deli_pdf", "jpg"); p.Format != FormatJPEG || p.Layout != LayoutLandscapeSingle {
		t.Fatalf("expected landscape jpg override, got %+v", p)
	}
	if p := ResolveProfileWithFormat("pesawaran_small_image", "pdf"); p.Format != FormatPDF || p.FileExtension() != ".pdf" {
		t.Fatalf("expected format override to pdf, got %+v", p)
	}
}

func TestRenderReceipts(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	outDir := t.TempDir()

	payment := PaymentHeader{
		ByrNo:     "TRX-001",
		ByrTgl:    "2025-02-10 10:00:00",
		KarNama:   "Kasir Test",
		PelNo:     "000123",
		PelNama:   "Budi Santoso",
		PelAlamat: "Jl. Merdeka No. 1",
		RekGol:    "2A",
		ByrAdm:    "3000",
	}
	bills := []PaymentBillItem{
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
		profile := ResolveProfile("pesawaran_small_image")
		profile.LogoPath = filepath.Join(repoRoot, profile.LogoPath)
		outPath := filepath.Join(outDir, "INV-TRX-001.jpg")

		if err := RenderSmallJPEG(profile, payment, bills, outPath); err != nil {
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
		profile := ResolveProfile("pesawaran_small_pdf")
		profile.LogoPath = filepath.Join(repoRoot, profile.LogoPath)
		outPath := filepath.Join(outDir, "INV-TRX-001.pdf")

		if err := RenderSmallPDF(profile, payment, bills, outPath); err != nil {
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

	t.Run("Landscape PDF (Tirta Deli)", func(t *testing.T) {
		profile := ResolveProfile("tirta_deli_pdf")
		profile.LogoPath = filepath.Join(repoRoot, profile.LogoPath)
		outPath := filepath.Join(outDir, "INV-BILL-001.pdf")

		single := SingleBillData{
			ByrNo:       "TRX-001",
			PelNo:       "000123",
			PelNama:     "Budi Santoso",
			PelAlamat:   "Jl. Merdeka No. 1",
			RekGol:      "2A",
			DkdKd:       "01",
			RekPeriode:  "Januari 2025",
			TglBaca:     "2025-01-25",
			RekStanlalu: "100",
			RekStankini: "120",
			RekPakai:    "20",
			RekUangair:  "50000",
			RekBeban:    "5000",
			RekAngsuran: "0",
			RekDenda:    "0",
			RekMaterai:  "0",
			ByrTotal:    "55000",
			LokIp:       "127.0.0.1",
			KarId:       "kasir-01",
		}

		if err := RenderLandscapePDF(profile, single, outPath); err != nil {
			t.Fatalf("RenderLandscapePDF failed: %v", err)
		}

		data, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("failed reading output PDF: %v", err)
		}
		if !bytes.HasPrefix(data, []byte("%PDF-")) {
			t.Fatalf("output does not have PDF magic header")
		}
	})

	t.Run("Landscape JPEG (Tirta Deli)", func(t *testing.T) {
		profile := ResolveProfile("tirta_deli_image")
		profile.LogoPath = filepath.Join(repoRoot, profile.LogoPath)
		outPath := filepath.Join(outDir, "INV-BILL-001.jpg")

		single := SingleBillData{
			ByrNo:       "TRX-001",
			PelNo:       "000123",
			PelNama:     "Budi Santoso",
			PelAlamat:   "Jl. Merdeka No. 1",
			RekGol:      "2A",
			DkdKd:       "01",
			RekPeriode:  "Januari 2025",
			TglBaca:     "2025-01-25",
			RekStanlalu: "100",
			RekStankini: "120",
			RekPakai:    "20",
			RekUangair:  "50000",
			RekBeban:    "5000",
			RekAngsuran: "0",
			RekDenda:    "0",
			RekMaterai:  "0",
			ByrTotal:    "55000",
			LokIp:       "127.0.0.1",
			KarId:       "kasir-01",
		}

		if err := RenderLandscapeJPEG(profile, single, outPath); err != nil {
			t.Fatalf("RenderLandscapeJPEG failed: %v", err)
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
		if img.Bounds().Dx() <= img.Bounds().Dy() {
			t.Fatalf("expected landscape dimensions (width > height), got %v", img.Bounds())
		}
	})
}
