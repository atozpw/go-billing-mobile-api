package repository

import (
	"context"

	"gorm.io/gorm"
)

type ReceiptCustomerSummary struct {
	PelNo    string
	PelNama  string
	ByrTgl   string
	ByrTotal string
}

type ReceiptBillSummary struct {
	RekNomor  string
	RekPeriod string
	ByrTotal  string
}

type ReceiptRepository struct {
	db *gorm.DB
}

func NewReceiptRepository(db *gorm.DB) *ReceiptRepository {
	return &ReceiptRepository{db: db}
}

func (r *ReceiptRepository) FindCustomerSummary(ctx context.Context, trxID string) (ReceiptCustomerSummary, bool, error) {
	const query = `
		SELECT
			a.pel_no,
			a.pel_nama,
			CONCAT(DAY(b.byr_tgl), ' ', MONTHNAME_ID(MONTH(b.byr_tgl)), ' ', YEAR(b.byr_tgl)) AS byr_tgl,
			SUM(b.byr_total) AS byr_total
		FROM tm_rekening a
		JOIN tm_pembayaran b ON b.rek_nomor = a.rek_nomor
		WHERE b.byr_no = ? AND b.byr_sts > 0
		GROUP BY b.byr_no
	`
	var customer ReceiptCustomerSummary
	res := r.db.WithContext(ctx).Raw(query, trxID).Scan(&customer)
	return customer, res.RowsAffected > 0, res.Error
}

func (r *ReceiptRepository) FindBillSummaries(ctx context.Context, trxID string) ([]ReceiptBillSummary, error) {
	const query = `
		SELECT
			a.rek_nomor,
			CONCAT(MONTHNAME_ID(a.rek_bln), ' ', a.rek_thn) AS rek_period,
			b.byr_total
		FROM tm_rekening a
		JOIN tm_pembayaran b ON b.rek_nomor = a.rek_nomor
		WHERE b.byr_no = ? AND b.byr_sts > 0
	`
	var bills []ReceiptBillSummary
	err := r.db.WithContext(ctx).Raw(query, trxID).Scan(&bills).Error
	return bills, err
}

func (r *ReceiptRepository) FindServiceFee(ctx context.Context, trxID string) (string, error) {
	const query = `
		SELECT byr_adm
		FROM tm_bayar_mobile
		WHERE byr_no = ? AND byr_sts > 0
	`
	var fee struct {
		ByrAdm string
	}
	err := r.db.WithContext(ctx).Raw(query, trxID).Scan(&fee).Error
	return fee.ByrAdm, err
}
