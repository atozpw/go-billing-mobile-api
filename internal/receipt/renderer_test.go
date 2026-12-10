package receipt

import (
	"bytes"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveProfile(t *testing.T) {
	if p := ResolveProfile(""); p.Name != DefaultProfileName || p.Layout != LayoutSmallMulti {
		t.Fatalf("expected default profile %q, got %+v", DefaultProfileName, p)
	}
	if p := ResolveProfile("unknown_profile"); p.Name != DefaultProfileName {
		t.Fatalf("expected fallback to default profile, got %q", p.Name)
	}
	if p := ResolveProfile("tirta_deli"); p.Layout != LayoutLandscapeSingle {
		t.Fatalf("unexpected tirta_deli profile: %+v", p)
	}
	if p := ResolveProfile("pesawaran_small_pdf"); p.Name != "pesawaran_small" {
		t.Fatalf("expected legacy suffix _pdf to resolve to pesawaran_small, got %+v", p)
	}
	if p := ResolveProfile("tirta_deli_image"); p.Name != "tirta_deli" || p.Layout != LayoutLandscapeSingle {
		t.Fatalf("expected legacy suffix _image to resolve to tirta_deli, got %+v", p)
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
		profile := ResolveProfile("pesawaran_small")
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
		profile := ResolveProfile("pesawaran_small")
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
		profile := ResolveProfile("tirta_deli")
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
		profile := ResolveProfile("tirta_deli")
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

	t.Run("Generate both PDF and JPG simultaneously", func(t *testing.T) {
		bothDir := t.TempDir()

		smallProfile := ResolveProfile("pesawaran_small")
		smallProfile.LogoPath = filepath.Join(repoRoot, smallProfile.LogoPath)
		if err := renderSmallAllFormats(smallProfile, payment, bills, bothDir, "TRX-BOTH"); err != nil {
			t.Fatalf("renderSmallAllFormats failed: %v", err)
		}
		for _, ext := range []string{".pdf", ".jpg"} {
			if _, err := os.Stat(filepath.Join(bothDir, "INV-TRX-BOTH"+ext)); err != nil {
				t.Fatalf("expected small %s file to exist: %v", ext, err)
			}
		}

		landscapeProfile := ResolveProfile("tirta_deli")
		landscapeProfile.LogoPath = filepath.Join(repoRoot, landscapeProfile.LogoPath)
		single := SingleBillData{
			ByrNo: "TRX-001", PelNo: "000123", PelNama: "Budi", RekUangair: "50000", ByrTotal: "55000",
		}
		if err := renderLandscapeAllFormats(landscapeProfile, single, bothDir, "BILL-BOTH"); err != nil {
			t.Fatalf("renderLandscapeAllFormats failed: %v", err)
		}
		for _, ext := range []string{".pdf", ".jpg"} {
			if _, err := os.Stat(filepath.Join(bothDir, "INV-BILL-BOTH"+ext)); err != nil {
				t.Fatalf("expected landscape %s file to exist: %v", ext, err)
			}
		}
	})
}
