package repository

import (
	"context"

	"gorm.io/gorm"
)

type BillSummary struct {
	RekNomor  string `json:"id"`
	RekPeriod string `json:"period"`
	RekTotal  string `json:"total"`
}

type BillDetail struct {
	RekNomor    string `json:"id"`
	RekPeriod   string `json:"period"`
	RekStanlalu string `json:"lastWm"`
	RekStankini string `json:"currentWm"`
	RekPakai    string `json:"waterUsage"`
	RekUangair  string `json:"amount"`
	RekAdm      string `json:"adminFee"`
	RekMeter    string `json:"meterCost"`
	RekDenda    string `json:"additionalAmount"`
	RekTotal    string `json:"total"`
}

type BillRepository struct {
	db *gorm.DB
}

func NewBillRepository(db *gorm.DB) *BillRepository {
	return &BillRepository{db: db}
}

func (r *BillRepository) FindUnpaidByCustomer(ctx context.Context, customerNo string) ([]BillSummary, error) {
	const query = `
		SELECT
			rek_nomor,
			CONCAT(MONTHNAME_ID(rek_bln), ' ', rek_thn) AS rek_period,
			(getDenda(rek_total, rek_bln, rek_thn) + rek_total) AS rek_total
		FROM tm_rekening
		WHERE pel_no = ? AND rek_sts = 1 AND rek_byr_sts = 0
	`
	var bills []BillSummary
	err := r.db.WithContext(ctx).Raw(query, customerNo).Scan(&bills).Error
	return bills, err
}

func (r *BillRepository) FindUnpaidByID(ctx context.Context, billID string) (BillDetail, bool, error) {
	const query = `
		SELECT
			rek_nomor,
			CONCAT(MONTHNAME_ID(rek_bln), ' ', rek_thn) AS rek_period,
			rek_stanlalu,
			rek_stankini,
			(rek_stankini - rek_stanlalu) AS rek_pakai,
			rek_uangair,
			rek_adm,
			rek_meter,
			getDenda(rek_total, rek_bln, rek_thn) AS rek_denda,
			(getDenda(rek_total, rek_bln, rek_thn) + rek_total) AS rek_total
		FROM tm_rekening
		WHERE rek_nomor = ? AND rek_sts = 1 AND rek_byr_sts = 0
	`
	var bill BillDetail
	res := r.db.WithContext(ctx).Raw(query, billID).Scan(&bill)
	return bill, res.RowsAffected > 0, res.Error
}
