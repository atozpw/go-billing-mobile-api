package repository

import (
	"context"

	"gorm.io/gorm"
)

type CustomerSummary struct {
	PelNo     string `json:"id"`
	PelNama   string `json:"name"`
	PelAlamat string `json:"address"`
}

type CustomerDetail struct {
	PelNo     string `json:"id"`
	PelNama   string `json:"name"`
	PelAlamat string `json:"address"`
	DkdKd     string `json:"zone"`
	GolKet    string `json:"group"`
	KpKet     string `json:"unit"`
	KpsKet    string `json:"status"`
}

type CustomerBill struct {
	RekNomor    string `json:"id"`
	RekThn      string `json:"year"`
	RekBln      string `json:"month"`
	RekStanlalu string `json:"lastWm"`
	RekStankini string `json:"currentWm"`
	RekPakai    string `json:"waterUsage"`
	RekUangair  string `json:"amount"`
	RekAdm      string `json:"adminFee"`
	RekMeter    string `json:"meterCost"`
	RekDenda    string `json:"additionalAmount"`
	RekTotal    string `json:"total"`
}

type CustomerRepository struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) *CustomerRepository {
	return &CustomerRepository{db: db}
}

func (r *CustomerRepository) Search(ctx context.Context, keyword string) ([]CustomerSummary, error) {
	const query = `
		SELECT pel_no, pel_nama, pel_alamat
		FROM tm_pelanggan
		WHERE pel_no LIKE ? OR pel_nama LIKE ?
	`
	pattern := "%" + keyword + "%"
	var customers []CustomerSummary
	err := r.db.WithContext(ctx).Raw(query, pattern, pattern).Scan(&customers).Error
	return customers, err
}

func (r *CustomerRepository) FindByNo(ctx context.Context, pelNo string) (CustomerDetail, bool, error) {
	const query = `
		SELECT
			a.pel_no,
			a.pel_nama,
			a.pel_alamat,
			a.dkd_kd,
			b.gol_ket,
			c.kp_ket,
			d.kps_ket
		FROM tm_pelanggan a
		JOIN tr_gol b ON b.gol_kode = a.gol_kode
		JOIN tr_kota_pelayanan c ON c.kp_kode = a.kp_kode
		JOIN tr_kondisi_ps d ON d.kps_kode = a.kps_kode
		WHERE a.pel_no = ?
	`
	var customer CustomerDetail
	res := r.db.WithContext(ctx).Raw(query, pelNo).Scan(&customer)
	return customer, res.RowsAffected > 0, res.Error
}

func (r *CustomerRepository) FindUnpaidBills(ctx context.Context, pelNo string) ([]CustomerBill, error) {
	const query = `
		SELECT
			rek_nomor,
			rek_thn,
			MONTHNAME_ID(rek_bln) AS rek_bln,
			rek_stanlalu,
			rek_stankini,
			(rek_stankini - rek_stanlalu) AS rek_pakai,
			rek_uangair,
			rek_adm,
			rek_meter,
			getDenda(rek_total, rek_bln, rek_thn) AS rek_denda,
			(getDenda(rek_total, rek_bln, rek_thn) + rek_total) AS rek_total
		FROM tm_rekening
		WHERE pel_no = ? AND rek_sts = 1 AND rek_byr_sts = 0
	`
	var bills []CustomerBill
	err := r.db.WithContext(ctx).Raw(query, pelNo).Scan(&bills).Error
	return bills, err
}
