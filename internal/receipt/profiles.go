package receipt

import "strings"

const DefaultProfileName = "pesawaran_small_image"

var builtinProfiles = map[string]Profile{
	"tirta_ogan_pdf": {
		Name:                  "tirta_ogan_pdf",
		Layout:                LayoutLandscapeSingle,
		Format:                FormatPDF,
		LogoPath:              "images/logo-ogan-ilir.jpg",
		NPWP:                  "NPWP : 02.543.074.5.312.000",
		WaterTableTotalHeader: "Biaya Air",
		LeftInfoLines: [3]string{
			"Bayarlah rekening secara tepat waktu",
			"untuk menghindari denda dan penutupan",
			"sambungan instalasi air minum.",
		},
		ContactLines: [6]string{
			"Email : pdam.t@yahoo.com",
			"Facebook : pdamtirtaoganilir",
			"Web : tirtaogan.com",
			"",
			"Kantor Pusat :",
			"Telp : 0711-7584400",
		},
	},
	"tirta_ogan_image": {
		Name:                  "tirta_ogan_image",
		Layout:                LayoutLandscapeSingle,
		Format:                FormatJPEG,
		LogoPath:              "images/logo-ogan-ilir.jpg",
		NPWP:                  "NPWP : 02.543.074.5.312.000",
		WaterTableTotalHeader: "Biaya Air",
		LeftInfoLines: [3]string{
			"Bayarlah rekening secara tepat waktu",
			"untuk menghindari denda dan penutupan",
			"sambungan instalasi air minum.",
		},
		ContactLines: [6]string{
			"Email : pdam.t@yahoo.com",
			"Facebook : pdamtirtaoganilir",
			"Web : tirtaogan.com",
			"",
			"Kantor Pusat :",
			"Telp : 0711-7584400",
		},
	},
	"tirta_deli_pdf": {
		Name:                  "tirta_deli_pdf",
		Layout:                LayoutLandscapeSingle,
		Format:                FormatPDF,
		LogoPath:              "images/logo-deli-serdang.png",
		NPWP:                  "NPWP : 01.457.276.2-125.000",
		WaterTableTotalHeader: "Total",
		LeftInfoLines: [3]string{
			"Email : perumdam@tirtadeli.co.id",
			"Web : http://www.tirtadeli.co.id",
			"",
		},
		ContactLines: [6]string{
			"Email : perumdam@tirtadeli.co.id",
			"Web : http://www.tirtadeli.co.id",
			"Kantor Pusat Lubuk Pakam",
			"No. Telp : 061 795 2911",
			"Pengaduan Pelanggan",
			"No. HP : 0812 6974 6240",
		},
	},
	"tirta_deli_image": {
		Name:                  "tirta_deli_image",
		Layout:                LayoutLandscapeSingle,
		Format:                FormatJPEG,
		LogoPath:              "images/logo-deli-serdang.png",
		NPWP:                  "NPWP : 01.457.276.2-125.000",
		WaterTableTotalHeader: "Total",
		LeftInfoLines: [3]string{
			"Email : perumdam@tirtadeli.co.id",
			"Web : http://www.tirtadeli.co.id",
			"",
		},
		ContactLines: [6]string{
			"Email : perumdam@tirtadeli.co.id",
			"Web : http://www.tirtadeli.co.id",
			"Kantor Pusat Lubuk Pakam",
			"No. Telp : 061 795 2911",
			"Pengaduan Pelanggan",
			"No. HP : 0812 6974 6240",
		},
	},
	"tirta_deli_small_pdf": {
		Name:              "tirta_deli_small_pdf",
		Layout:            LayoutSmallMulti,
		Format:            FormatPDF,
		LogoPath:          "images/logo-deli-serdang.png",
		CompanyName:       "PERUMDA AIR MINUM TIRTA DELI",
		NPWP:              "NPWP : 01.457.276.2-125.000",
		DefaultServiceFee: 1500,
		BillLabelWidth:    16,
		WaterChargeLabel:  "Uang Air",
		FixedFeeLabel:     "Beban Tetap",
		DisclaimerEntity:  "PDAM",
	},
	"tirta_deli_small_image": {
		Name:              "tirta_deli_small_image",
		Layout:            LayoutSmallMulti,
		Format:            FormatJPEG,
		LogoPath:          "images/logo-deli-serdang.png",
		CompanyName:       "PERUMDA AIR MINUM TIRTA DELI",
		NPWP:              "NPWP : 01.457.276.2-125.000",
		DefaultServiceFee: 1500,
		BillLabelWidth:    16,
		WaterChargeLabel:  "Uang Air",
		FixedFeeLabel:     "Beban Tetap",
		DisclaimerEntity:  "PDAM",
	},
	"pesawaran_small_pdf": {
		Name:              "pesawaran_small_pdf",
		Layout:            LayoutSmallMulti,
		Format:            FormatPDF,
		LogoPath:          "images/logo-pesawaran.jpeg",
		CompanyName:       "PERUMDA AIR MINUM KAB. PESAWARAN",
		NPWP:              "NPWP : 03.230.992.4-325.000",
		DefaultServiceFee: 3000,
		BillLabelWidth:    21,
		WaterChargeLabel:  "Pemakaian Air  (Rp)",
		FixedFeeLabel:     "Biaya Administrasi",
		DisclaimerEntity:  "PERUMDAM",
		FooterNotice:      "Pengaduan pelanggan & info pemasangan baru 0821-8548-1881",
	},
	"pesawaran_small_image": {
		Name:              "pesawaran_small_image",
		Layout:            LayoutSmallMulti,
		Format:            FormatJPEG,
		LogoPath:          "images/logo-pesawaran.jpeg",
		CompanyName:       "PERUMDA AIR MINUM KAB. PESAWARAN",
		NPWP:              "NPWP : 03.230.992.4-325.000",
		DefaultServiceFee: 3000,
		BillLabelWidth:    21,
		WaterChargeLabel:  "Pemakaian Air  (Rp)",
		FixedFeeLabel:     "Biaya Administrasi",
		DisclaimerEntity:  "PERUMDAM",
		FooterNotice:      "Pengaduan pelanggan & info pemasangan baru 0821-8548-1881",
	},
}

func ResolveProfile(name string) Profile {
	key := strings.TrimSpace(strings.ToLower(name))
	if profile, ok := builtinProfiles[key]; ok {
		return profile
	}
	return builtinProfiles[DefaultProfileName]
}

func ResolveProfileWithFormat(name, formatOverride string) Profile {
	profile := ResolveProfile(name)
	switch strings.TrimSpace(strings.ToLower(formatOverride)) {
	case "image", "img", "jpg", "jpeg":
		profile.Format = FormatJPEG
	case "pdf":
		profile.Format = FormatPDF
	}
	return profile
}
