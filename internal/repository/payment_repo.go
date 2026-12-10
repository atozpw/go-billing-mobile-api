package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

var ErrBillUnavailable = errors.New("tagihan tidak ditemukan atau sudah dibayar")

type PaymentListItem struct {
	ByrNo      string `json:"id"`
	PelNo      string `json:"customerNo"`
	PelNama    string `json:"customerName"`
	ByrTgl     string `json:"trxDate"`
	ByrJam     string `json:"trxTime"`
	RekThn     string `json:"billYear"`
	RekBln     string `json:"billMonth"`
	RekPakai   string `json:"waterUsage"`
	RekUangair string `json:"amount"`
	RekAdm     string `json:"adminFee"`
	RekMeter   string `json:"meterCost"`
	RekDenda   string `json:"additionalAmount"`
	ByrTotal   string `json:"trxTotal"`
}

type PaymentBillDetail struct {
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
	RekLayanan  string `json:"serviceFee"`
	RekTotal    string `json:"total"`
}

type PaymentDetail struct {
	ByrNo     string              `json:"id"`
	ByrTgl    string              `json:"trxDate"`
	KarNama   string              `json:"cashier"`
	PelNo     string              `json:"customerNo"`
	PelNama   string              `json:"customerName"`
	PelAlamat string              `json:"customerAddress"`
	RekGol    string              `json:"customerGroup"`
	Detail    []PaymentBillDetail `json:"billDetails" gorm:"-"`
}

type StorePaymentBill struct {
	Id     string
	Amount string
}

type StorePaymentParams struct {
	TrxID    string
	TrxDate  string
	Cashier  string
	ClientIP string
	Amount   string
	Fee      string
	Total    string
	Bills    []StorePaymentBill
}

type PaymentRepository struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

func (r *PaymentRepository) FindByDateAndCashier(ctx context.Context, date, cashierID string) ([]PaymentListItem, error) {
	const query = `
		SELECT
			b.byr_no,
			a.pel_no,
			a.pel_nama,
			DATE_FORMAT(b.byr_tgl, '%Y-%m-%d') AS byr_tgl,
			DATE_FORMAT(b.byr_tgl, '%H:%i:%s') AS byr_jam,
			a.rek_thn,
			MONTHNAME_ID(a.rek_bln) AS rek_bln,
			(a.rek_stankini - a.rek_stanlalu) AS rek_pakai,
			a.rek_uangair,
			a.rek_adm,
			a.rek_meter,
			a.rek_denda,
			b.byr_total
		FROM tm_rekening a
		JOIN tm_pembayaran b ON b.rek_nomor = a.rek_nomor
		WHERE DATE_FORMAT(b.byr_tgl, '%Y-%m-%d') = ?
		  AND b.kar_id = ?
		  AND b.byr_sts > 0
		ORDER BY b.byr_tgl
	`
	var payments []PaymentListItem
	err := r.db.WithContext(ctx).Raw(query, date, cashierID).Scan(&payments).Error
	return payments, err
}

func (r *PaymentRepository) FindDetail(ctx context.Context, paymentID, cashierID string) (PaymentDetail, bool, error) {
	const billsQuery = `
		SELECT
			a.rek_nomor,
			b.rek_thn,
			MONTHNAME_ID(b.rek_bln) AS rek_bln,
			b.rek_stanlalu,
			b.rek_stankini,
			(b.rek_stankini - b.rek_stanlalu) AS rek_pakai,
			b.rek_uangair,
			b.rek_adm,
			b.rek_meter,
			b.rek_denda,
			0 AS rek_layanan,
			(b.rek_denda + b.rek_total) AS rek_total
		FROM tm_pembayaran a
		JOIN tm_rekening b ON b.rek_nomor = a.rek_nomor
		WHERE a.byr_no = ? AND a.kar_id = ? AND a.byr_sts > 0
	`
	var bills []PaymentBillDetail
	if err := r.db.WithContext(ctx).Raw(billsQuery, paymentID, cashierID).Scan(&bills).Error; err != nil {
		return PaymentDetail{}, false, err
	}

	const headerQuery = `
		SELECT
			a.byr_no,
			DATE_FORMAT(a.byr_tgl, '%Y-%m-%d %H:%i:%s') AS byr_tgl,
			b.kar_nama,
			c.pel_no,
			c.pel_nama,
			c.pel_alamat,
			c.rek_gol
		FROM tm_pembayaran a
		JOIN tm_karyawan b ON b.kar_id = a.kar_id
		JOIN tm_rekening c ON c.rek_nomor = a.rek_nomor
		WHERE a.byr_no = ? AND a.kar_id = ? AND a.byr_sts > 0
		ORDER BY a.rek_nomor DESC
		LIMIT 1
	`
	var payment PaymentDetail
	res := r.db.WithContext(ctx).Raw(headerQuery, paymentID, cashierID).Scan(&payment)
	if res.Error != nil {
		return PaymentDetail{}, false, res.Error
	}
	if res.RowsAffected == 0 {
		return PaymentDetail{}, false, nil
	}

	payment.Detail = bills
	return payment, true, nil
}

func (r *PaymentRepository) Store(ctx context.Context, params StorePaymentParams) error {
	const (
		lockSerialQuery = `
			SELECT sys_value1
			FROM system_parameter
			WHERE sys_param = 'RESI' AND sys_value = ?
			FOR UPDATE
		`
		markBillPaidQuery = `
			UPDATE tm_rekening
			SET rek_denda = getDenda(rek_total, rek_bln, rek_thn), rek_byr_sts = 1
			WHERE rek_nomor = ? AND rek_sts = 1 AND rek_byr_sts = 0
		`
		insertPaymentQuery = `
			INSERT INTO tm_pembayaran (
				byr_no, byr_tgl, byr_serial, rek_nomor, kar_id,
				lok_ip, byr_loket, byr_total, byr_cetak, byr_upd_sts, byr_sts
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`
		updateSerialQuery = `
			UPDATE system_parameter
			SET sys_value1 = ?
			WHERE sys_param = 'RESI' AND sys_value = ?
		`
		insertSummaryQuery = `
			INSERT INTO tm_bayar_mobile (
				byr_no, byr_tgl, kar_id, rek_total, byr_adm,
				byr_total, byr_dibayar, byr_kembali, byr_sts
			) VALUES (?, ?, ?, ?, ?, ?, 0, 0, ?)
		`
	)

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var sysParam struct {
			SysValue1 int
		}
		if err := tx.Raw(lockSerialQuery, params.Cashier).Scan(&sysParam).Error; err != nil {
			return err
		}

		trxSerial := sysParam.SysValue1

		for _, billItem := range params.Bills {
			billRes := tx.Exec(markBillPaidQuery, billItem.Id)
			if billRes.Error != nil {
				return billRes.Error
			}
			if billRes.RowsAffected == 0 {
				return ErrBillUnavailable
			}

			if err := tx.Exec(
				insertPaymentQuery,
				params.TrxID, params.TrxDate, trxSerial, billItem.Id, params.Cashier,
				params.ClientIP, "N", billItem.Amount, 0, params.TrxDate, 1,
			).Error; err != nil {
				return err
			}

			trxSerial++
		}

		if err := tx.Exec(updateSerialQuery, trxSerial, params.Cashier).Error; err != nil {
			return err
		}

		return tx.Exec(
			insertSummaryQuery,
			params.TrxID, params.TrxDate, params.Cashier, params.Amount, params.Fee, params.Total, 1,
		).Error
	})
}
