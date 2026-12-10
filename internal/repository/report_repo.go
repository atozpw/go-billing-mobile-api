package repository

import (
	"context"

	"gorm.io/gorm"
)

type ReportItem struct {
	ByrNo    string `json:"id"`
	PelNo    string `json:"customerNo"`
	PelNama  string `json:"customerName"`
	ByrJam   string `json:"trxTime"`
	ByrTotal string `json:"trxTotal"`
}

type ReportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

func (r *ReportRepository) FindByDateAndCashier(ctx context.Context, date, cashierID string) ([]ReportItem, error) {
	const query = `
		SELECT
			b.byr_no,
			a.pel_no,
			a.pel_nama,
			DATE_FORMAT(b.byr_tgl, '%H:%i:%s') AS byr_jam,
			c.byr_total
		FROM tm_rekening a
		JOIN tm_pembayaran b ON b.rek_nomor = a.rek_nomor
		JOIN tm_bayar_mobile c ON c.byr_no = b.byr_no
		WHERE DATE_FORMAT(b.byr_tgl, '%Y-%m-%d') = ?
		  AND b.kar_id = ?
		  AND b.byr_sts > 0
		GROUP BY b.byr_no
		ORDER BY b.byr_tgl DESC
	`
	var reports []ReportItem
	err := r.db.WithContext(ctx).Raw(query, date, cashierID).Scan(&reports).Error
	return reports, err
}
