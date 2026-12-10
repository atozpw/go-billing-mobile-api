package receipt

import "strings"

const DefaultProfileName = "pesawaran_small"

var builtinProfiles = map[string]Profile{
	"tirta_ogan": {
		Name:                  "tirta_ogan",
		Layout:                LayoutLandscapeSingle,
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
	"tirta_deli": {
		Name:                  "tirta_deli",
		Layout:                LayoutLandscapeSingle,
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
	"tirta_deli_small": {
		Name:              "tirta_deli_small",
		Layout:            LayoutSmallMulti,
		LogoPath:          "images/logo-deli-serdang.png",
		CompanyName:       "PERUMDA AIR MINUM TIRTA DELI",
		NPWP:              "NPWP : 01.457.276.2-125.000",
		DefaultServiceFee: 1500,
		BillLabelWidth:    16,
		WaterChargeLabel:  "Uang Air",
		FixedFeeLabel:     "Beban Tetap",
		DisclaimerEntity:  "PDAM",
	},
	"pesawaran_small": {
		Name:              "pesawaran_small",
		Layout:            LayoutSmallMulti,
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
	key = strings.TrimSuffix(key, "_pdf")
	key = strings.TrimSuffix(key, "_image")

	if profile, ok := builtinProfiles[key]; ok {
		return profile
	}
	return builtinProfiles[DefaultProfileName]
}
