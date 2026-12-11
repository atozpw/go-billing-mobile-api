package receipt

import "strings"

const DefaultProfileName = "pesawaran"

var builtinProfiles = map[string]Profile{
	"tirta_ogan": {
		Name:              "tirta_ogan",
		LogoPath:          "images/logo-ogan-ilir.jpg",
		CompanyName:       "PERUMDA AIR MINUM TIRTA OGAN",
		NPWP:              "NPWP : 02.543.074.5.312.000",
		DefaultServiceFee: 5000,
		BillLabelWidth:    21,
		WaterChargeLabel:  "Pemakaian Air",
		FixedFeeLabel:     "Biaya Tetap",
		DisclaimerEntity:  "PDAM",
	},
	"tirta_deli": {
		Name:              "tirta_deli",
		LogoPath:          "images/logo-deli-serdang.png",
		CompanyName:       "PERUMDA AIR MINUM TIRTA DELI",
		NPWP:              "NPWP : 01.457.276.2-125.000",
		DefaultServiceFee: 1500,
		BillLabelWidth:    16,
		WaterChargeLabel:  "Uang Air",
		FixedFeeLabel:     "Beban Tetap",
		DisclaimerEntity:  "PDAM",
	},
	"pesawaran": {
		Name:              "pesawaran",
		LogoPath:          "images/logo-pesawaran.jpeg",
		CompanyName:       "PERUMDA AIR MINUM KAB. PESAWARAN",
		NPWP:              "NPWP : 03.230.992.4-325.000",
		DefaultServiceFee: 3000,
		BillLabelWidth:    21,
		WaterChargeLabel:  "Pemakaian Air",
		FixedFeeLabel:     "Biaya Administrasi",
		DisclaimerEntity:  "PERUMDAM",
		FooterNotice:      "Pengaduan pelanggan & info pemasangan baru 0821-8548-1881",
	},
}

func ResolveProfile(name string) Profile {
	key := strings.TrimSpace(strings.ToLower(name))
	key = strings.TrimSuffix(key, "_pdf")
	key = strings.TrimSuffix(key, "_image")
	key = strings.TrimSuffix(key, "_small")

	if profile, ok := builtinProfiles[key]; ok {
		return profile
	}
	return builtinProfiles[DefaultProfileName]
}
