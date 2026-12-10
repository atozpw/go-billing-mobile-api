package receipt

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/atozpw/go-billing-mobile-api/helpers"
)

const smallSeparator = "---------------------------------------------------------------------------"

func RenderLandscapePDF(profile Profile, data SingleBillData, outputPath string) error {
	canvas := newPDFCanvas("L", "Arial", 8)
	if err := drawLandscapeReceipt(canvas, profile, data); err != nil {
		return err
	}
	return canvas.savePDF(outputPath)
}

func RenderLandscapeJPEG(profile Profile, data SingleBillData, outputPath string) error {
	const (
		pageWidthMm  = 210.0 // A5 landscape width
		pageHeightMm = 148.0 // A5 landscape height
		dpi          = 200.0
	)

	canvas, err := newImageCanvas(pageWidthMm, pageHeightMm, dpi)
	if err != nil {
		return err
	}
	defer canvas.close()

	if err := drawLandscapeReceipt(canvas, profile, data); err != nil {
		return err
	}
	return canvas.saveJPEG(outputPath, 95)
}

func drawLandscapeReceipt(c receiptCanvas, profile Profile, data SingleBillData) error {
	uangAir, _ := strconv.Atoi(data.RekUangair)
	beban, _ := strconv.Atoi(data.RekBeban)
	angsuran, _ := strconv.Atoi(data.RekAngsuran)
	denda, _ := strconv.Atoi(data.RekDenda)
	materai, _ := strconv.Atoi(data.RekMaterai)
	total, _ := strconv.Atoi(data.ByrTotal)

	c.ln(10)
	if err := c.image(profile.LogoPath, 11, 13, 15, 0); err != nil {
		return err
	}

	c.setFontSize(16)
	c.setFontStyle("B")
	_ = c.cell(60, 0, "", "", 0, "C")
	_ = c.cell(130, 0, "BUKTI PEMBAYARAN", "", 1, "C")
	c.ln(10)

	c.setFontSize(8)
	c.setFontStyle("B")
	_ = c.cell(60, 5, "Yth. Bapak/Ibu", "", 0, "L")
	_ = c.cell(26, 5, "No. Pelanggan", "TB", 0, "L")
	_ = c.cell(21, 5, "Golongan", "TB", 0, "L")
	_ = c.cell(19, 5, "Rayon", "TB", 0, "L")
	_ = c.cell(26, 5, "Bulan", "TB", 0, "L")
	c.setFontSize(9)
	_ = c.cell(38, 5, "#"+data.ByrNo, "", 1, "R")

	c.setFontSize(8)
	c.setFontStyle("B")
	_ = c.cell(60, 5, data.PelNama, "", 0, "L")
	c.setFontStyle("")
	_ = c.cell(26, 5, data.PelNo, "", 0, "L")
	_ = c.cell(21, 5, data.RekGol, "", 0, "L")
	_ = c.cell(19, 5, data.DkdKd, "", 0, "L")
	_ = c.cell(26, 5, data.RekPeriode, "", 1, "L")
	_ = c.cell(60, 5, data.PelAlamat, "", 2, "L")

	c.setFontSize(10)
	c.setFontStyle("B")
	_ = c.cell(60, 5, "", "", 0, "L")
	_ = c.cell(130, 5, "RINCIAN PERHITUNGAN BIAYA AIR", "", 1, "C")
	c.ln(2)

	c.setFontSize(8)
	c.setFontStyle("")
	_ = c.cell(60, 5, profile.LeftInfoLines[0], "", 0, "L")
	c.setFontStyle("B")
	_ = c.cell(26, 5, "Tanggal Baca", "TB", 0, "L")
	_ = c.cell(21, 5, "Stand Lalu", "TB", 0, "L")
	_ = c.cell(19, 5, "Stand Kini", "TB", 0, "L")
	_ = c.cell(26, 5, "Pemakaian", "TB", 0, "L")
	_ = c.cell(38, 5, profile.WaterTableTotalHeader, "TB", 1, "L")

	c.setFontStyle("")
	_ = c.cell(60, 5, profile.LeftInfoLines[1], "", 0, "L")
	_ = c.cell(26, 5, data.TglBaca, "", 0, "L")
	_ = c.cell(21, 5, data.RekStanlalu, "", 0, "L")
	_ = c.cell(19, 5, data.RekStankini, "", 0, "L")
	_ = c.cell(26, 5, data.RekPakai, "", 0, "L")
	_ = c.cell(38, 5, helpers.CurrencyFormat(uangAir), "", 1, "L")
	_ = c.cell(60, 5, profile.LeftInfoLines[2], "", 1, "L")

	_ = c.cell(60, 5, "", "", 0, "L")
	c.setFontSize(10)
	c.setFontStyle("B")
	_ = c.cell(130, 5, "RINGKASAN BIAYA", "", 1, "C")
	c.ln(2)

	summaryRows := [6]struct {
		label string
		value int
	}{
		{"Pemakaian Air :", uangAir},
		{"Beban Tetap :", beban},
		{"Angsuran :", angsuran},
		{"Denda :", denda},
		{"Materai :", materai},
		{"Total Bulan Ini :", total},
	}

	c.setFontSize(8)
	c.setFontStyle("")
	for i, row := range summaryRows {
		_ = c.cell(60, 5, profile.ContactLines[i], "", 0, "L")
		_ = c.cell(45, 5, row.label, "", 0, "R")
		_ = c.cell(50, 5, helpers.CurrencyFormat(row.value), "", 1, "R")
	}

	c.ln(2)
	c.setFontStyle("B")
	_ = c.cell(60, 5, profile.NPWP, "", 0, "L")
	_ = c.cell(130, 5, "Terbilang : "+helpers.NumberToWords(total)+" Rupiah", "TB", 1, "C")
	c.ln(4)

	c.setFontStyle("I")
	c.setFontSize(7)
	_ = c.cell(190, 4, "["+time.Now().Format("02/01/2006 15:04")+"|"+data.LokIp+"|"+data.KarId+"]", "", 1, "R")
	_ = c.cell(190, 4, "Rekening ini dibuat oleh komputer, tanda tangan pejabat PDAM tidak diperlukan dan sebagai bukti pembayaran yang sah.", "", 1, "R")

	return nil
}

func RenderSmallPDF(profile Profile, payment PaymentHeader, bills []PaymentBillItem, outputPath string) error {
	canvas := newPDFCanvas("P", "Courier", 8)
	if err := drawSmallReceipt(canvas, profile, payment, bills); err != nil {
		return err
	}
	return canvas.savePDF(outputPath)
}

func RenderSmallJPEG(profile Profile, payment PaymentHeader, bills []PaymentBillItem, outputPath string) error {
	const (
		pageWidthMm  = 148.0 // A5 portrait width
		pageHeightMm = 210.0 // A5 portrait height
		dpi          = 200.0
	)

	billsHeight := float64(len(bills)) * 28.0
	if len(bills) > 1 {
		billsHeight += float64(len(bills)-1) * 2.0
	}
	neededHeightMm := 74.0 + billsHeight + 32.0 + 10.0
	heightMm := pageHeightMm
	if neededHeightMm > heightMm {
		heightMm = neededHeightMm
	}

	canvas, err := newImageCanvas(pageWidthMm, heightMm, dpi)
	if err != nil {
		return err
	}
	defer canvas.close()

	if err := drawSmallReceipt(canvas, profile, payment, bills); err != nil {
		return err
	}
	return canvas.saveJPEG(outputPath, 95)
}

func formatLabeledValue(label string, width int, value string) string {
	return fmt.Sprintf("%-*s: %s", width, label, value)
}

func drawSmallReceipt(c receiptCanvas, profile Profile, payment PaymentHeader, bills []PaymentBillItem) error {
	labelWidth := profile.BillLabelWidth
	if labelWidth <= 0 {
		labelWidth = 21
	}

	c.ln(10)
	if err := c.image(profile.LogoPath, 11, 16, 15, 0); err != nil {
		return err
	}

	c.setFontSize(8)
	c.setFontStyle("B")
	_ = c.cell(17, 0, "", "", 0, "L")
	_ = c.cell(100, 0, profile.CompanyName, "", 1, "L")
	c.setFontStyle("")
	_ = c.cell(17, 8, "", "", 0, "L")
	_ = c.cell(100, 8, profile.NPWP, "", 1, "L")
	c.ln(4)

	c.setFontSize(9)
	c.setFontStyle("B")
	_ = c.cell(130, 4, "BUKTI PEMBAYARAN", "", 1, "C")
	c.setFontSize(8)
	c.setFontStyle("")
	_ = c.cell(130, 4, smallSeparator, "", 1, "L")
	_ = c.cell(130, 4, "No. Transaksi   : "+payment.ByrNo, "", 1, "L")
	_ = c.cell(130, 4, "Waktu           : "+payment.ByrTgl, "", 1, "L")
	_ = c.cell(130, 4, "Kasir           : "+payment.KarNama, "", 1, "L")
	c.ln(2)
	_ = c.cell(130, 4, "No. Pelanggan   : "+payment.PelNo, "", 1, "L")
	_ = c.cell(130, 4, "Nama            : "+payment.PelNama, "", 1, "L")
	_ = c.cell(130, 4, "Alamat          : "+payment.PelAlamat, "", 1, "L")
	_ = c.cell(130, 4, "Golongan        : "+payment.RekGol, "", 1, "L")
	_ = c.cell(130, 4, smallSeparator, "", 1, "L")

	totalRekening := 0
	for i, bill := range bills {
		pakai, _ := strconv.Atoi(bill.RekPakai)
		uangAir, _ := strconv.Atoi(bill.RekUangair)
		beban, _ := strconv.Atoi(bill.RekBeban)
		denda, _ := strconv.Atoi(bill.RekDenda)
		materai, _ := strconv.Atoi(bill.RekMaterai)
		total, _ := strconv.Atoi(bill.RekTotal)

		totalRekening += total

		if i > 0 {
			c.ln(2)
		}

		c.setFontStyle("B")
		_ = c.cell(60, 4, "Rekening "+bill.RekBln+" "+bill.RekThn, "", 0, "L")
		c.setFontStyle("")
		_ = c.cell(70, 4, formatLabeledValue("Stand Meter", labelWidth, bill.RekStanlalu+" - "+bill.RekStankini), "", 1, "L")
		_ = c.cell(60, 4, "", "", 0, "L")
		_ = c.cell(70, 4, formatLabeledValue("Pemakaian", labelWidth, helpers.CurrencyFormat(pakai)+" m3"), "", 1, "L")
		_ = c.cell(60, 4, "", "", 0, "L")
		_ = c.cell(70, 4, formatLabeledValue(profile.WaterChargeLabel, labelWidth, helpers.CurrencyFormat(uangAir)), "", 1, "L")
		_ = c.cell(60, 4, "", "", 0, "L")
		_ = c.cell(70, 4, formatLabeledValue(profile.FixedFeeLabel, labelWidth, helpers.CurrencyFormat(beban)), "", 1, "L")
		_ = c.cell(60, 4, "", "", 0, "L")
		_ = c.cell(70, 4, formatLabeledValue("Denda", labelWidth, helpers.CurrencyFormat(denda)), "", 1, "L")
		_ = c.cell(60, 4, "", "", 0, "L")
		_ = c.cell(70, 4, formatLabeledValue("Materai", labelWidth, helpers.CurrencyFormat(materai)), "", 1, "L")
		_ = c.cell(60, 4, "", "", 0, "L")
		_ = c.cell(70, 4, formatLabeledValue("Total", labelWidth, helpers.CurrencyFormat(total)), "", 1, "L")
	}

	serviceFee := profile.DefaultServiceFee
	if parsedFee, err := strconv.Atoi(strings.TrimSpace(payment.ByrAdm)); err == nil && parsedFee > 0 {
		serviceFee = parsedFee
	}

	blankPrefix := strings.Repeat(" ", labelWidth) + ": "

	_ = c.cell(130, 4, smallSeparator, "", 1, "L")
	_ = c.cell(60, 4, "Total Rekening", "", 0, "L")
	_ = c.cell(70, 4, blankPrefix+helpers.CurrencyFormat(totalRekening), "", 1, "L")
	_ = c.cell(60, 4, "Biaya Layanan", "", 0, "L")
	_ = c.cell(70, 4, blankPrefix+helpers.CurrencyFormat(serviceFee), "", 1, "L")
	c.setFontStyle("B")
	_ = c.cell(60, 4, "Grand Total", "", 0, "L")
	_ = c.cell(70, 4, blankPrefix+helpers.CurrencyFormat(totalRekening+serviceFee), "", 1, "L")

	c.ln(5)
	c.setFontStyle("I")
	_ = c.cell(130, 3, fmt.Sprintf("Rekening ini dibuat oleh komputer, tanda tangan pejabat %s tidak", profile.DisclaimerEntity), "", 1, "L")
	_ = c.cell(130, 3, "diperlukan dan sebagai bukti pembayaran yang sah.", "", 1, "L")

	if profile.FooterNotice != "" {
		c.ln(2)
		_ = c.cell(130, 3, profile.FooterNotice, "", 1, "L")
	}

	return nil
}
