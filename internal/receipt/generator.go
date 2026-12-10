package receipt

import (
	"errors"
	"fmt"
	"path/filepath"

	"gorm.io/gorm"
)

const singleBillReceiptQuery = `
	SELECT
		b.byr_no,
		a.pel_no,
		a.pel_nama,
		a.pel_alamat,
		a.rek_gol,
		a.dkd_kd,
		CONCAT(MONTHNAME_ID(a.rek_bln), ' ', a.rek_thn) AS rek_periode,
		a.tgl_baca,
		a.rek_stanlalu,
		a.rek_stankini,
		(a.rek_stankini - a.rek_stanlalu) AS rek_pakai,
		a.rek_uangair,
		(a.rek_adm + a.rek_meter) AS rek_beban,
		a.rek_angsuran,
		a.rek_denda,
		a.rek_materai,
		b.byr_total,
		b.lok_ip,
		b.kar_id
	FROM tm_rekening a
	JOIN tm_pembayaran b ON b.rek_nomor = a.rek_nomor AND b.byr_sts > 0
	WHERE a.rek_nomor = ?
`

const paymentHeaderQuery = `
	SELECT
		a.byr_no,
		DATE_FORMAT(a.byr_tgl, '%Y-%m-%d %H:%i:%s') AS byr_tgl,
		b.kar_nama,
		c.pel_no,
		c.pel_nama,
		c.pel_alamat,
		c.rek_gol,
		COALESCE(m.byr_adm, '') AS byr_adm
	FROM tm_pembayaran a
	JOIN tm_karyawan b ON b.kar_id = a.kar_id
	JOIN tm_rekening c ON c.rek_nomor = a.rek_nomor
	LEFT JOIN tm_bayar_mobile m ON m.byr_no = a.byr_no AND m.byr_sts > 0
	WHERE a.byr_no = ? AND a.byr_sts > 0
	ORDER BY a.rek_nomor DESC
	LIMIT 1
`

const paymentBillsQuery = `
	SELECT
		b.rek_thn,
		MONTHNAME_ID(b.rek_bln) AS rek_bln,
		b.rek_stanlalu,
		b.rek_stankini,
		(b.rek_stankini - b.rek_stanlalu) AS rek_pakai,
		b.rek_uangair,
		(b.rek_adm + b.rek_meter) AS rek_beban,
		b.rek_denda,
		b.rek_materai,
		(b.rek_denda + b.rek_materai + b.rek_total) AS rek_total
	FROM tm_pembayaran a
	JOIN tm_rekening b ON b.rek_nomor = a.rek_nomor
	WHERE a.byr_no = ? AND a.byr_sts > 0
`

func GenerateForPayment(db *gorm.DB, profile Profile, outputDir, trxID string, billIDs []string) error {
	if outputDir == "" {
		outputDir = filepath.Join("storages", "public")
	}

	if profile.Layout == LayoutLandscapeSingle {
		for _, billID := range billIDs {
			var data SingleBillData
			if err := db.Raw(singleBillReceiptQuery, billID).Scan(&data).Error; err != nil {
				return fmt.Errorf("query single bill receipt (billId=%s): %w", billID, err)
			}
			if err := renderLandscapeAllFormats(profile, data, outputDir, billID); err != nil {
				return fmt.Errorf("render landscape receipt (billId=%s): %w", billID, err)
			}
		}
		return nil
	}

	var payment PaymentHeader
	if err := db.Raw(paymentHeaderQuery, trxID).Scan(&payment).Error; err != nil {
		return fmt.Errorf("query payment header (trxId=%s): %w", trxID, err)
	}

	var bills []PaymentBillItem
	if err := db.Raw(paymentBillsQuery, trxID).Scan(&bills).Error; err != nil {
		return fmt.Errorf("query payment bills (trxId=%s): %w", trxID, err)
	}

	return renderSmallAllFormats(profile, payment, bills, outputDir, trxID)
}

func renderLandscapeAllFormats(profile Profile, data SingleBillData, outputDir, billID string) error {
	basePath := filepath.Join(outputDir, "INV-"+billID)
	pdfErr := RenderLandscapePDF(profile, data, basePath+".pdf")
	jpgErr := RenderLandscapeJPEG(profile, data, basePath+".jpg")
	return errors.Join(pdfErr, jpgErr)
}

func renderSmallAllFormats(profile Profile, payment PaymentHeader, bills []PaymentBillItem, outputDir, trxID string) error {
	basePath := filepath.Join(outputDir, "INV-"+trxID)
	pdfErr := RenderSmallPDF(profile, payment, bills, basePath+".pdf")
	jpgErr := RenderSmallJPEG(profile, payment, bills, basePath+".jpg")
	return errors.Join(pdfErr, jpgErr)
}
