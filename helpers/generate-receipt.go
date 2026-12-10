package helpers

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/atozpw/go-billing-mobile-api/configs"
	"github.com/gin-gonic/gin"
	"github.com/go-pdf/fpdf"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/gomonobold"
	"golang.org/x/image/font/gofont/gomonoitalic"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

func GenerateReceiptTirtaOgan(id string) {

	var receipt struct {
		ByrNo       string
		PelNo       string
		PelNama     string
		PelAlamat   string
		RekGol      string
		DkdKd       string
		RekPeriode  string
		TglBaca     string
		RekStanlalu string
		RekStankini string
		RekPakai    string
		RekUangair  string
		RekBeban    string
		RekAngsuran string
		RekDenda    string
		RekMaterai  string
		ByrTotal    string
		LokIp       string
		KarId       string
	}

	configs.DB.Raw("SELECT b.byr_no, a.pel_no, a.pel_nama, a.pel_alamat, a.rek_gol, a.dkd_kd, CONCAT(MONTHNAME_ID(a.rek_bln), ' ', a.rek_thn) AS rek_periode, a.tgl_baca, a.rek_stanlalu, a.rek_stankini, (a.rek_stankini - a.rek_stanlalu) AS rek_pakai, a.rek_uangair, (a.rek_adm + a.rek_meter) AS rek_beban, a.rek_angsuran, a.rek_denda, a.rek_materai, b.byr_total, b.lok_ip, b.kar_id FROM tm_rekening a JOIN tm_pembayaran b ON b.rek_nomor = a.rek_nomor AND b.byr_sts > 0 WHERE a.rek_nomor = ?", id).Scan(&receipt)

	strToIntUangAir, _ := strconv.Atoi(receipt.RekUangair)
	strToIntBeban, _ := strconv.Atoi(receipt.RekBeban)
	strToIntAngsuran, _ := strconv.Atoi(receipt.RekAngsuran)
	strToIntDenda, _ := strconv.Atoi(receipt.RekDenda)
	strToIntMaterai, _ := strconv.Atoi(receipt.RekMaterai)
	strToIntTotal, _ := strconv.Atoi(receipt.ByrTotal)

	pdf := fpdf.New("L", "mm", "A5", "")
	pdf.AddPage()
	pdf.Ln(10)
	pdf.Image("images/logo-ogan-ilir.jpg", 11, 13, 15, 0, false, "", 0, "")
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(60, 0, "", "", 0, "C", false, 0, "")
	pdf.CellFormat(130, 0, "BUKTI PEMBAYARAN", "", 1, "C", false, 0, "")
	pdf.Ln(10)
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(60, 5, "Yth. Bapak/Ibu", "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, "No. Pelanggan", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, "Golongan", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, "Rayon", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, "Bulan", "TB", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(38, 5, "#"+receipt.ByrNo, "", 1, "R", false, 0, "")
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(60, 5, receipt.PelNama, "", 0, "L", false, 0, "")
	pdf.SetFontStyle("")
	pdf.CellFormat(26, 5, receipt.PelNo, "", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, receipt.RekGol, "", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, receipt.DkdKd, "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, receipt.RekPeriode, "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 5, receipt.PelAlamat, "", 2, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(60, 5, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(130, 5, "RINCIAN PERHITUNGAN BIAYA AIR", "", 1, "C", false, 0, "")
	pdf.Ln(2)
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(60, 5, "Bayarlah rekening secara tepat waktu", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(26, 5, "Tanggal Baca", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, "Stand Lalu", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, "Stand Kini", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, "Pemakaian", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(38, 5, "Biaya Air", "TB", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(60, 5, "untuk menghindari denda dan penutupan", "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, receipt.TglBaca, "", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, receipt.RekStanlalu, "", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, receipt.RekStankini, "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, receipt.RekPakai, "", 0, "L", false, 0, "")
	pdf.CellFormat(38, 5, CurrencyFormat(strToIntUangAir), "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 5, "sambungan instalasi air minum.", "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 5, "", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(130, 5, "RINGKASAN BIAYA", "", 1, "C", false, 0, "")
	pdf.Ln(2)
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(60, 5, "Email : pdam.t@yahoo.com", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Pemakaian Air :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntUangAir), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "Facebook : pdamtirtaoganilir", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Beban Tetap :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntBeban), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "Web : tirtaogan.com", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Angsuran :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntAngsuran), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Denda :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntDenda), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "Kantor Pusat :", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Materai :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntMaterai), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "Telp : 0711-7584400", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Total Bulan Ini :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntTotal), "", 1, "R", false, 0, "")
	pdf.Ln(2)
	pdf.SetFontStyle("B")
	pdf.CellFormat(60, 5, "NPWP : 02.543.074.5.312.000", "", 0, "L", false, 0, "")
	pdf.CellFormat(130, 5, "Terbilang : "+NumberToWords(strToIntTotal)+" Rupiah", "TB", 1, "C", false, 0, "")
	pdf.Ln(4)
	pdf.SetFontStyle("I")
	pdf.SetFontSize(7)
	pdf.CellFormat(190, 4, "["+time.Now().Format("02/01/2006 15:04")+"|"+receipt.LokIp+"|"+receipt.KarId+"]", "", 1, "R", false, 0, "")
	pdf.CellFormat(190, 4, "Rekening ini dibuat oleh komputer, tanda tangan pejabat PDAM tidak diperlukan dan sebagai bukti pembayaran yang sah.", "", 1, "R", false, 0, "")
	pdf.OutputFileAndClose("storages/public/INV-" + id + ".pdf")

}

func GenerateReceiptTirtaDeli(id string) {

	var receipt struct {
		ByrNo       string
		PelNo       string
		PelNama     string
		PelAlamat   string
		RekGol      string
		DkdKd       string
		RekPeriode  string
		TglBaca     string
		RekStanlalu string
		RekStankini string
		RekPakai    string
		RekUangair  string
		RekBeban    string
		RekAngsuran string
		RekDenda    string
		RekMaterai  string
		ByrTotal    string
		LokIp       string
		KarId       string
	}

	configs.DB.Raw("SELECT b.byr_no, a.pel_no, a.pel_nama, a.pel_alamat, a.rek_gol, a.dkd_kd, CONCAT(MONTHNAME_ID(a.rek_bln), ' ', a.rek_thn) AS rek_periode, a.tgl_baca, a.rek_stanlalu, a.rek_stankini, (a.rek_stankini - a.rek_stanlalu) AS rek_pakai, a.rek_uangair, (a.rek_adm + a.rek_meter) AS rek_beban, a.rek_angsuran, a.rek_denda, a.rek_materai, b.byr_total, b.lok_ip, b.kar_id FROM tm_rekening a JOIN tm_pembayaran b ON b.rek_nomor = a.rek_nomor AND b.byr_sts > 0 WHERE a.rek_nomor = ?", id).Scan(&receipt)

	strToIntUangAir, _ := strconv.Atoi(receipt.RekUangair)
	strToIntBeban, _ := strconv.Atoi(receipt.RekBeban)
	strToIntAngsuran, _ := strconv.Atoi(receipt.RekAngsuran)
	strToIntDenda, _ := strconv.Atoi(receipt.RekDenda)
	strToIntMaterai, _ := strconv.Atoi(receipt.RekMaterai)
	strToIntTotal, _ := strconv.Atoi(receipt.ByrTotal)

	pdf := fpdf.New("L", "mm", "A5", "")
	pdf.AddPage()
	pdf.Ln(10)
	pdf.Image("images/logo-deli-serdang.png", 11, 13, 15, 0, false, "", 0, "")
	pdf.SetFont("Arial", "B", 16)
	pdf.CellFormat(60, 0, "", "", 0, "C", false, 0, "")
	pdf.CellFormat(130, 0, "BUKTI PEMBAYARAN", "", 1, "C", false, 0, "")
	pdf.Ln(10)
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(60, 5, "Yth. Bapak/Ibu", "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, "No. Pelanggan", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, "Golongan", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, "Rayon", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, "Bulan", "TB", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 9)
	pdf.CellFormat(38, 5, "#"+receipt.ByrNo, "", 1, "R", false, 0, "")
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(60, 5, receipt.PelNama, "", 0, "L", false, 0, "")
	pdf.SetFontStyle("")
	pdf.CellFormat(26, 5, receipt.PelNo, "", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, receipt.RekGol, "", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, receipt.DkdKd, "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, receipt.RekPeriode, "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 5, receipt.PelAlamat, "", 2, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(60, 5, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(130, 5, "RINCIAN PERHITUNGAN BIAYA AIR", "", 1, "C", false, 0, "")
	pdf.Ln(2)
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(60, 5, "Email : perumdam@tirtadeli.co.id", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 8)
	pdf.CellFormat(26, 5, "Tanggal Baca", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, "Stand Lalu", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, "Stand Kini", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, "Pemakaian", "TB", 0, "L", false, 0, "")
	pdf.CellFormat(38, 5, "Total", "TB", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(60, 5, "Web : http://www.tirtadeli.co.id", "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, receipt.TglBaca, "", 0, "L", false, 0, "")
	pdf.CellFormat(21, 5, receipt.RekStanlalu, "", 0, "L", false, 0, "")
	pdf.CellFormat(19, 5, receipt.RekStankini, "", 0, "L", false, 0, "")
	pdf.CellFormat(26, 5, receipt.RekPakai, "", 0, "L", false, 0, "")
	pdf.CellFormat(38, 5, CurrencyFormat(strToIntUangAir), "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 5, "", "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 5, "", "", 0, "L", false, 0, "")
	pdf.SetFont("Arial", "B", 10)
	pdf.CellFormat(130, 5, "RINGKASAN BIAYA", "", 1, "C", false, 0, "")
	pdf.Ln(2)
	pdf.SetFont("Arial", "", 8)
	pdf.CellFormat(60, 5, "Email : perumdam@tirtadeli.co.id", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Pemakaian Air :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntUangAir), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "Web : http://www.tirtadeli.co.id", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Beban Tetap :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntBeban), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "Kantor Pusat Lubuk Pakam", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Angsuran :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntAngsuran), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "No. Telp : 061 795 2911", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Denda :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntDenda), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "Pengaduan Pelanggan", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Materai :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntMaterai), "", 1, "R", false, 0, "")
	pdf.CellFormat(60, 5, "No. HP : 0812 6974 6240", "", 0, "L", false, 0, "")
	pdf.CellFormat(45, 5, "Total Bulan Ini :", "", 0, "R", false, 0, "")
	pdf.CellFormat(50, 5, CurrencyFormat(strToIntTotal), "", 1, "R", false, 0, "")
	pdf.Ln(2)
	pdf.SetFontStyle("B")
	pdf.CellFormat(60, 5, "NPWP : 01.457.276.2-125.000", "", 0, "L", false, 0, "")
	pdf.CellFormat(130, 5, "Terbilang : "+NumberToWords(strToIntTotal)+" Rupiah", "TB", 1, "C", false, 0, "")
	pdf.Ln(4)
	pdf.SetFontStyle("I")
	pdf.SetFontSize(7)
	pdf.CellFormat(190, 4, "["+time.Now().Format("02/01/2006 15:04")+"|"+receipt.LokIp+"|"+receipt.KarId+"]", "", 1, "R", false, 0, "")
	pdf.CellFormat(190, 4, "Rekening ini dibuat oleh komputer, tanda tangan pejabat PDAM tidak diperlukan dan sebagai bukti pembayaran yang sah.", "", 1, "R", false, 0, "")
	pdf.OutputFileAndClose("storages/public/INV-" + id + ".pdf")

}

func GenerateReceiptTirtaDeliSmall(id string) {

	var payment struct {
		ByrNo     string
		ByrTgl    string
		KarNama   string
		PelNo     string
		PelNama   string
		PelAlamat string
		RekGol    string
	}

	configs.DB.Raw("SELECT a.byr_no, DATE_FORMAT(a.byr_tgl, '%Y-%m-%d %H:%i:%s') AS byr_tgl, b.kar_nama, c.pel_no, c.pel_nama, c.pel_alamat, c.rek_gol FROM tm_pembayaran a JOIN tm_karyawan b ON b.kar_id = a.kar_id JOIN tm_rekening c ON c.rek_nomor = a.rek_nomor WHERE a.byr_no = ? AND a.byr_sts > 0 ORDER BY a.rek_nomor DESC LIMIT 1", id).Scan(&payment)

	var bills []struct {
		RekThn      string
		RekBln      string
		RekStanlalu string
		RekStankini string
		RekPakai    string
		RekUangair  string
		RekBeban    string
		RekDenda    string
		RekMaterai  string
		RekTotal    string
	}

	configs.DB.Raw("SELECT b.rek_thn, MONTHNAME_ID(b.rek_bln) AS rek_bln, b.rek_stanlalu, b.rek_stankini, (b.rek_stankini - b.rek_stanlalu) AS rek_pakai, b.rek_uangair, (b.rek_adm + b.rek_meter) AS rek_beban, b.rek_denda, b.rek_materai, (b.rek_denda + b.rek_materai + b.rek_total) AS rek_total FROM tm_pembayaran a JOIN tm_rekening b ON b.rek_nomor = a.rek_nomor WHERE a.byr_no = ? AND a.byr_sts > 0", id).Scan(&bills)

	pdf := fpdf.New("P", "mm", "A5", "")
	pdf.AddPage()
	pdf.Ln(10)
	pdf.Image("images/logo-deli-serdang.png", 11, 16, 15, 0, false, "", 0, "")
	pdf.SetFont("Courier", "", 8)
	pdf.SetFontStyle("B")
	pdf.CellFormat(17, 0, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(100, 0, "PERUMDA AIR MINUM TIRTA DELI", "", 1, "L", false, 0, "")
	pdf.SetFontStyle("")
	pdf.CellFormat(17, 8, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(100, 8, "NPWP : 01.457.276.2-125.000", "", 1, "L", false, 0, "")
	pdf.Ln(4)
	pdf.SetFontSize(9)
	pdf.SetFontStyle("B")
	pdf.CellFormat(130, 4, "BUKTI PEMBAYARAN", "", 1, "C", false, 0, "")
	pdf.SetFontSize(8)
	pdf.SetFontStyle("")
	pdf.CellFormat(130, 4, "---------------------------------------------------------------------------", "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "No. Transaksi   : "+payment.ByrNo, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Waktu           : "+payment.ByrTgl, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Kasir           : "+payment.KarNama, "", 1, "L", false, 0, "")
	pdf.Ln(2)
	pdf.CellFormat(130, 4, "No. Pelanggan   : "+payment.PelNo, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Nama            : "+payment.PelNama, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Alamat          : "+payment.PelAlamat, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Golongan        : "+payment.RekGol, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "---------------------------------------------------------------------------", "", 1, "L", false, 0, "")

	totalRekening := 0

	for i := 0; i < len(bills); i++ {
		strToIntPakai, _ := strconv.Atoi(bills[i].RekPakai)
		strToIntUangAir, _ := strconv.Atoi(bills[i].RekUangair)
		strToIntBeban, _ := strconv.Atoi(bills[i].RekBeban)
		strToIntDenda, _ := strconv.Atoi(bills[i].RekDenda)
		strToIntMaterai, _ := strconv.Atoi(bills[i].RekMaterai)
		strToIntTotal, _ := strconv.Atoi(bills[i].RekTotal)

		totalRekening += strToIntTotal

		if i > 0 {
			pdf.Ln(2)
		}

		pdf.SetFontStyle("B")
		pdf.CellFormat(60, 4, "Rekening "+bills[i].RekBln+" "+bills[i].RekThn, "", 0, "L", false, 0, "")
		pdf.SetFontStyle("")
		pdf.CellFormat(70, 4, "Stand Meter     : "+bills[i].RekStanlalu+" - "+bills[i].RekStankini, "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Pemakaian       : "+CurrencyFormat(strToIntPakai)+" m3", "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Uang Air        : "+CurrencyFormat(strToIntUangAir), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Beban Tetap     : "+CurrencyFormat(strToIntBeban), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Denda           : "+CurrencyFormat(strToIntDenda), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Materai         : "+CurrencyFormat(strToIntMaterai), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Total           : "+CurrencyFormat(strToIntTotal), "", 1, "L", false, 0, "")
	}

	pdf.CellFormat(130, 4, "---------------------------------------------------------------------------", "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 4, "Total Rekening", "", 0, "L", false, 0, "")
	pdf.CellFormat(70, 4, "                : "+CurrencyFormat(totalRekening), "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 4, "Biaya Layanan", "", 0, "L", false, 0, "")
	pdf.CellFormat(70, 4, "                : 1,500", "", 1, "L", false, 0, "")
	pdf.SetFontStyle("B")
	pdf.CellFormat(60, 4, "Grand Total", "", 0, "L", false, 0, "")
	pdf.CellFormat(70, 4, "                : "+CurrencyFormat(totalRekening+1500), "", 1, "L", false, 0, "")
	pdf.Ln(5)
	pdf.SetFontStyle("I")
	pdf.CellFormat(130, 3, "Rekening ini dibuat oleh komputer, tanda tangan pejabat PDAM tidak", "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 3, "diperlukan dan sebagai bukti pembayaran yang sah.", "", 1, "L", false, 0, "")
	pdf.OutputFileAndClose("storages/public/INV-" + id + ".pdf")

}

func GenerateReceiptPesawaranSmall(id string) {

	var payment struct {
		ByrNo     string
		ByrTgl    string
		KarNama   string
		PelNo     string
		PelNama   string
		PelAlamat string
		RekGol    string
	}

	configs.DB.Raw("SELECT a.byr_no, DATE_FORMAT(a.byr_tgl, '%Y-%m-%d %H:%i:%s') AS byr_tgl, b.kar_nama, c.pel_no, c.pel_nama, c.pel_alamat, c.rek_gol FROM tm_pembayaran a JOIN tm_karyawan b ON b.kar_id = a.kar_id JOIN tm_rekening c ON c.rek_nomor = a.rek_nomor WHERE a.byr_no = ? AND a.byr_sts > 0 ORDER BY a.rek_nomor DESC LIMIT 1", id).Scan(&payment)

	var bills []struct {
		RekThn      string
		RekBln      string
		RekStanlalu string
		RekStankini string
		RekPakai    string
		RekUangair  string
		RekBeban    string
		RekDenda    string
		RekMaterai  string
		RekTotal    string
	}

	configs.DB.Raw("SELECT b.rek_thn, MONTHNAME_ID(b.rek_bln) AS rek_bln, b.rek_stanlalu, b.rek_stankini, (b.rek_stankini - b.rek_stanlalu) AS rek_pakai, b.rek_uangair, (b.rek_adm + b.rek_meter) AS rek_beban, b.rek_denda, b.rek_materai, (b.rek_denda + b.rek_materai + b.rek_total) AS rek_total FROM tm_pembayaran a JOIN tm_rekening b ON b.rek_nomor = a.rek_nomor WHERE a.byr_no = ? AND a.byr_sts > 0", id).Scan(&bills)

	pdf := fpdf.New("P", "mm", "A5", "")
	pdf.AddPage()
	pdf.Ln(10)
	pdf.Image("images/logo-pesawaran.jpeg", 11, 16, 15, 0, false, "", 0, "")
	pdf.SetFont("Courier", "", 8)
	pdf.SetFontStyle("B")
	pdf.CellFormat(17, 0, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(100, 0, "PERUMDA AIR MINUM KAB. PESAWARAN", "", 1, "L", false, 0, "")
	pdf.SetFontStyle("")
	pdf.CellFormat(17, 8, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(100, 8, "NPWP : 03.230.992.4-325.000", "", 1, "L", false, 0, "")
	pdf.Ln(4)
	pdf.SetFontSize(9)
	pdf.SetFontStyle("B")
	pdf.CellFormat(130, 4, "BUKTI PEMBAYARAN", "", 1, "C", false, 0, "")
	pdf.SetFontSize(8)
	pdf.SetFontStyle("")
	pdf.CellFormat(130, 4, "---------------------------------------------------------------------------", "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "No. Transaksi   : "+payment.ByrNo, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Waktu           : "+payment.ByrTgl, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Kasir           : "+payment.KarNama, "", 1, "L", false, 0, "")
	pdf.Ln(2)
	pdf.CellFormat(130, 4, "No. Pelanggan   : "+payment.PelNo, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Nama            : "+payment.PelNama, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Alamat          : "+payment.PelAlamat, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "Golongan        : "+payment.RekGol, "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 4, "---------------------------------------------------------------------------", "", 1, "L", false, 0, "")

	totalRekening := 0

	for i := 0; i < len(bills); i++ {
		strToIntPakai, _ := strconv.Atoi(bills[i].RekPakai)
		strToIntUangAir, _ := strconv.Atoi(bills[i].RekUangair)
		strToIntBeban, _ := strconv.Atoi(bills[i].RekBeban)
		strToIntDenda, _ := strconv.Atoi(bills[i].RekDenda)
		strToIntMaterai, _ := strconv.Atoi(bills[i].RekMaterai)
		strToIntTotal, _ := strconv.Atoi(bills[i].RekTotal)

		totalRekening += strToIntTotal

		if i > 0 {
			pdf.Ln(2)
		}

		pdf.SetFontStyle("B")
		pdf.CellFormat(60, 4, "Rekening "+bills[i].RekBln+" "+bills[i].RekThn, "", 0, "L", false, 0, "")
		pdf.SetFontStyle("")
		pdf.CellFormat(70, 4, "Stand Meter          : "+bills[i].RekStanlalu+" - "+bills[i].RekStankini, "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Pemakaian            : "+CurrencyFormat(strToIntPakai)+" m3", "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Pemakaian Air  (Rp)  : "+CurrencyFormat(strToIntUangAir), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Biaya Administrasi   : "+CurrencyFormat(strToIntBeban), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Denda                : "+CurrencyFormat(strToIntDenda), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Materai              : "+CurrencyFormat(strToIntMaterai), "", 1, "L", false, 0, "")
		pdf.CellFormat(60, 4, "", "", 0, "L", false, 0, "")
		pdf.CellFormat(70, 4, "Total                : "+CurrencyFormat(strToIntTotal), "", 1, "L", false, 0, "")
	}

	pdf.CellFormat(130, 4, "---------------------------------------------------------------------------", "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 4, "Total Rekening", "", 0, "L", false, 0, "")
	pdf.CellFormat(70, 4, "                     : "+CurrencyFormat(totalRekening), "", 1, "L", false, 0, "")
	pdf.CellFormat(60, 4, "Biaya Layanan", "", 0, "L", false, 0, "")
	pdf.CellFormat(70, 4, "                     : 3,000", "", 1, "L", false, 0, "")
	pdf.SetFontStyle("B")
	pdf.CellFormat(60, 4, "Grand Total", "", 0, "L", false, 0, "")
	pdf.CellFormat(70, 4, "                     : "+CurrencyFormat(totalRekening+3000), "", 1, "L", false, 0, "")
	pdf.Ln(5)
	pdf.SetFontStyle("I")
	pdf.CellFormat(130, 3, "Rekening ini dibuat oleh komputer, tanda tangan pejabat PERUMDAM tidak", "", 1, "L", false, 0, "")
	pdf.CellFormat(130, 3, "diperlukan dan sebagai bukti pembayaran yang sah.", "", 1, "L", false, 0, "")
	pdf.Ln(2)
	pdf.CellFormat(130, 3, "Pengaduan pelanggan & info pemasangan baru 0821-8548-1881", "", 1, "L", false, 0, "")
	pdf.OutputFileAndClose("storages/public/INV-" + id + ".pdf")

}

type pesawaranPaymentData struct {
	ByrNo     string
	ByrTgl    string
	KarNama   string
	PelNo     string
	PelNama   string
	PelAlamat string
	RekGol    string
}

type pesawaranBillData struct {
	RekThn      string
	RekBln      string
	RekStanlalu string
	RekStankini string
	RekPakai    string
	RekUangair  string
	RekBeban    string
	RekDenda    string
	RekMaterai  string
	RekTotal    string
}

var (
	receiptMonoFontsOnce sync.Once
	receiptMonoRegular   *opentype.Font
	receiptMonoBold      *opentype.Font
	receiptMonoItalic    *opentype.Font
	receiptMonoFontErr   error
)

func loadReceiptMonoFonts() error {
	receiptMonoFontsOnce.Do(func() {
		receiptMonoRegular, receiptMonoFontErr = opentype.Parse(gomono.TTF)
		if receiptMonoFontErr != nil {
			return
		}
		receiptMonoBold, receiptMonoFontErr = opentype.Parse(gomonobold.TTF)
		if receiptMonoFontErr != nil {
			return
		}
		receiptMonoItalic, receiptMonoFontErr = opentype.Parse(gomonoitalic.TTF)
	})
	return receiptMonoFontErr
}

type receiptImageCanvas struct {
	img     *image.RGBA
	dpi     float64
	lMargin float64
	tMargin float64
	cMargin float64
	x       float64
	y       float64
	sizePt  float64
	style   string
	faces   map[string]font.Face
}

func newReceiptImageCanvas(widthMm, heightMm, dpi float64) (*receiptImageCanvas, error) {
	if err := loadReceiptMonoFonts(); err != nil {
		return nil, err
	}

	wPx := int(math.Round(widthMm * dpi / 25.4))
	hPx := int(math.Round(heightMm * dpi / 25.4))
	img := image.NewRGBA(image.Rect(0, 0, wPx, hPx))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)

	const defaultMarginMm = 28.35 / (72.0 / 25.4) // Matches fpdf default margin (~10.00125mm)

	return &receiptImageCanvas{
		img:     img,
		dpi:     dpi,
		lMargin: defaultMarginMm,
		tMargin: defaultMarginMm,
		cMargin: defaultMarginMm / 10.0,
		x:       defaultMarginMm,
		y:       defaultMarginMm,
		sizePt:  8,
		style:   "",
		faces:   make(map[string]font.Face),
	}, nil
}

func (rc *receiptImageCanvas) close() {
	for _, f := range rc.faces {
		_ = f.Close()
	}
}

func (rc *receiptImageCanvas) mmToPx(mm float64) float64 {
	return mm * rc.dpi / 25.4
}

func (rc *receiptImageCanvas) getFace() (font.Face, error) {
	key := fmt.Sprintf("%s_%.2f", rc.style, rc.sizePt)
	if f, ok := rc.faces[key]; ok {
		return f, nil
	}

	var otFont *opentype.Font
	switch rc.style {
	case "B":
		otFont = receiptMonoBold
	case "I":
		otFont = receiptMonoItalic
	default:
		otFont = receiptMonoRegular
	}

	face, err := opentype.NewFace(otFont, &opentype.FaceOptions{
		Size:    rc.sizePt,
		DPI:     rc.dpi,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}
	rc.faces[key] = face
	return face, nil
}

func (rc *receiptImageCanvas) ln(h float64) {
	rc.x = rc.lMargin
	rc.y += h
}

func (rc *receiptImageCanvas) setFontSize(sizePt float64) {
	rc.sizePt = sizePt
}

func (rc *receiptImageCanvas) setFontStyle(style string) {
	rc.style = style
}

func (rc *receiptImageCanvas) image(path string, xMm, yMm, wMm, hMm float64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	srcImg, _, err := image.Decode(f)
	if err != nil {
		return err
	}

	srcBounds := srcImg.Bounds()
	dstW := int(math.Round(rc.mmToPx(wMm)))
	var dstH int
	if hMm == 0 {
		dstH = int(math.Round(float64(dstW) * float64(srcBounds.Dy()) / float64(srcBounds.Dx())))
	} else {
		dstH = int(math.Round(rc.mmToPx(hMm)))
	}

	dstX := int(math.Round(rc.mmToPx(xMm)))
	dstY := int(math.Round(rc.mmToPx(yMm)))
	dstRect := image.Rect(dstX, dstY, dstX+dstW, dstY+dstH)
	xdraw.CatmullRom.Scale(rc.img, dstRect, srcImg, srcBounds, xdraw.Over, nil)
	return nil
}

func (rc *receiptImageCanvas) cellFormat(w, h float64, txt string, ln int, align string) error {
	if txt != "" {
		face, err := rc.getFace()
		if err != nil {
			return err
		}

		textWidthPx := float64(font.MeasureString(face, txt)) / 64.0
		textWidthMm := textWidthPx * 25.4 / rc.dpi

		var dx float64
		switch align {
		case "C":
			dx = (w - textWidthMm) / 2.0
		case "R":
			dx = w - rc.cMargin - textWidthMm
		default:
			dx = rc.cMargin
		}

		fontSizeMm := rc.sizePt * 25.4 / 72.0
		baselineMm := rc.y + 0.5*h + 0.3*fontSizeMm

		d := &font.Drawer{
			Dst:  rc.img,
			Src:  image.NewUniform(color.Black),
			Face: face,
			Dot: fixed.Point26_6{
				X: fixed.I(int(math.Round(rc.mmToPx(rc.x + dx)))),
				Y: fixed.I(int(math.Round(rc.mmToPx(baselineMm)))),
			},
		}
		d.DrawString(txt)
	}

	if ln == 1 {
		rc.x = rc.lMargin
		rc.y += h
	} else {
		rc.x += w
	}
	return nil
}

func (rc *receiptImageCanvas) saveJPEG(outputPath string, quality int) error {
	if err := os.MkdirAll(filepath.Dir(outputPath), os.ModePerm); err != nil {
		return err
	}
	outFile, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer outFile.Close()

	return jpeg.Encode(outFile, rc.img, &jpeg.Options{Quality: quality})
}

func renderReceiptPesawaranSmallImage(payment pesawaranPaymentData, bills []pesawaranBillData, logoPath string, outputPath string) error {
	const (
		pageWidthMm  = 148.0 // A5 portrait width
		pageHeightMm = 210.0 // A5 portrait height
		dpi          = 200.0
	)

	// Calculate required height (use exact A5 height unless bills overflow A5)
	billsHeight := float64(len(bills)) * 28.0
	if len(bills) > 1 {
		billsHeight += float64(len(bills)-1) * 2.0
	}
	neededHeightMm := 74.0 + billsHeight + 32.0 + 10.0
	heightMm := pageHeightMm
	if neededHeightMm > heightMm {
		heightMm = neededHeightMm
	}

	rc, err := newReceiptImageCanvas(pageWidthMm, heightMm, dpi)
	if err != nil {
		return err
	}
	defer rc.close()

	rc.ln(10)
	if err := rc.image(logoPath, 11, 16, 15, 0); err != nil {
		return err
	}
	rc.setFontSize(8)
	rc.setFontStyle("B")
	_ = rc.cellFormat(17, 0, "", 0, "L")
	_ = rc.cellFormat(100, 0, "PERUMDA AIR MINUM KAB. PESAWARAN", 1, "L")
	rc.setFontStyle("")
	_ = rc.cellFormat(17, 8, "", 0, "L")
	_ = rc.cellFormat(100, 8, "NPWP : 03.230.992.4-325.000", 1, "L")
	rc.ln(4)
	rc.setFontSize(9)
	rc.setFontStyle("B")
	_ = rc.cellFormat(130, 4, "BUKTI PEMBAYARAN", 1, "C")
	rc.setFontSize(8)
	rc.setFontStyle("")
	_ = rc.cellFormat(130, 4, "---------------------------------------------------------------------------", 1, "L")
	_ = rc.cellFormat(130, 4, "No. Transaksi   : "+payment.ByrNo, 1, "L")
	_ = rc.cellFormat(130, 4, "Waktu           : "+payment.ByrTgl, 1, "L")
	_ = rc.cellFormat(130, 4, "Kasir           : "+payment.KarNama, 1, "L")
	rc.ln(2)
	_ = rc.cellFormat(130, 4, "No. Pelanggan   : "+payment.PelNo, 1, "L")
	_ = rc.cellFormat(130, 4, "Nama            : "+payment.PelNama, 1, "L")
	_ = rc.cellFormat(130, 4, "Alamat          : "+payment.PelAlamat, 1, "L")
	_ = rc.cellFormat(130, 4, "Golongan        : "+payment.RekGol, 1, "L")
	_ = rc.cellFormat(130, 4, "---------------------------------------------------------------------------", 1, "L")

	totalRekening := 0

	for i := 0; i < len(bills); i++ {
		strToIntPakai, _ := strconv.Atoi(bills[i].RekPakai)
		strToIntUangAir, _ := strconv.Atoi(bills[i].RekUangair)
		strToIntBeban, _ := strconv.Atoi(bills[i].RekBeban)
		strToIntDenda, _ := strconv.Atoi(bills[i].RekDenda)
		strToIntMaterai, _ := strconv.Atoi(bills[i].RekMaterai)
		strToIntTotal, _ := strconv.Atoi(bills[i].RekTotal)

		totalRekening += strToIntTotal

		if i > 0 {
			rc.ln(2)
		}

		rc.setFontStyle("B")
		_ = rc.cellFormat(60, 4, "Rekening "+bills[i].RekBln+" "+bills[i].RekThn, 0, "L")
		rc.setFontStyle("")
		_ = rc.cellFormat(70, 4, "Stand Meter          : "+bills[i].RekStanlalu+" - "+bills[i].RekStankini, 1, "L")
		_ = rc.cellFormat(60, 4, "", 0, "L")
		_ = rc.cellFormat(70, 4, "Pemakaian            : "+CurrencyFormat(strToIntPakai)+" m3", 1, "L")
		_ = rc.cellFormat(60, 4, "", 0, "L")
		_ = rc.cellFormat(70, 4, "Pemakaian Air  (Rp)  : "+CurrencyFormat(strToIntUangAir), 1, "L")
		_ = rc.cellFormat(60, 4, "", 0, "L")
		_ = rc.cellFormat(70, 4, "Biaya Administrasi   : "+CurrencyFormat(strToIntBeban), 1, "L")
		_ = rc.cellFormat(60, 4, "", 0, "L")
		_ = rc.cellFormat(70, 4, "Denda                : "+CurrencyFormat(strToIntDenda), 1, "L")
		_ = rc.cellFormat(60, 4, "", 0, "L")
		_ = rc.cellFormat(70, 4, "Materai              : "+CurrencyFormat(strToIntMaterai), 1, "L")
		_ = rc.cellFormat(60, 4, "", 0, "L")
		_ = rc.cellFormat(70, 4, "Total                : "+CurrencyFormat(strToIntTotal), 1, "L")
	}

	_ = rc.cellFormat(130, 4, "---------------------------------------------------------------------------", 1, "L")
	_ = rc.cellFormat(60, 4, "Total Rekening", 0, "L")
	_ = rc.cellFormat(70, 4, "                     : "+CurrencyFormat(totalRekening), 1, "L")
	_ = rc.cellFormat(60, 4, "Biaya Layanan", 0, "L")
	_ = rc.cellFormat(70, 4, "                     : 3,000", 1, "L")
	rc.setFontStyle("B")
	_ = rc.cellFormat(60, 4, "Grand Total", 0, "L")
	_ = rc.cellFormat(70, 4, "                     : "+CurrencyFormat(totalRekening+3000), 1, "L")
	rc.ln(5)
	rc.setFontStyle("I")
	_ = rc.cellFormat(130, 3, "Rekening ini dibuat oleh komputer, tanda tangan pejabat PERUMDAM tidak", 1, "L")
	_ = rc.cellFormat(130, 3, "diperlukan dan sebagai bukti pembayaran yang sah.", 1, "L")
	rc.ln(2)
	_ = rc.cellFormat(130, 3, "Pengaduan pelanggan & info pemasangan baru 0821-8548-1881", 1, "L")

	return rc.saveJPEG(outputPath, 95)
}

func GenerateReceiptPesawaranSmallImage(id string) {

	var payment pesawaranPaymentData

	configs.DB.Raw("SELECT a.byr_no, DATE_FORMAT(a.byr_tgl, '%Y-%m-%d %H:%i:%s') AS byr_tgl, b.kar_nama, c.pel_no, c.pel_nama, c.pel_alamat, c.rek_gol FROM tm_pembayaran a JOIN tm_karyawan b ON b.kar_id = a.kar_id JOIN tm_rekening c ON c.rek_nomor = a.rek_nomor WHERE a.byr_no = ? AND a.byr_sts > 0 ORDER BY a.rek_nomor DESC LIMIT 1", id).Scan(&payment)

	var bills []pesawaranBillData

	configs.DB.Raw("SELECT b.rek_thn, MONTHNAME_ID(b.rek_bln) AS rek_bln, b.rek_stanlalu, b.rek_stankini, (b.rek_stankini - b.rek_stanlalu) AS rek_pakai, b.rek_uangair, (b.rek_adm + b.rek_meter) AS rek_beban, b.rek_denda, b.rek_materai, (b.rek_denda + b.rek_materai + b.rek_total) AS rek_total FROM tm_pembayaran a JOIN tm_rekening b ON b.rek_nomor = a.rek_nomor WHERE a.byr_no = ? AND a.byr_sts > 0", id).Scan(&bills)

	if err := renderReceiptPesawaranSmallImage(payment, bills, "images/logo-pesawaran.jpeg", "storages/public/INV-"+id+".jpg"); err != nil {
		fmt.Fprintf(gin.DefaultWriter, "[%s] [GenerateReceiptPesawaranSmallImage] Error generate receipt image (id=%s): %v\n", time.Now().Format("2006-01-02 15:04:05"), id, err)
	}

}
