package receipt

type LayoutType string

const (
	LayoutLandscapeSingle LayoutType = "landscape_single"
	LayoutSmallMulti      LayoutType = "small_multi"
)

type OutputFormat string

const (
	FormatPDF  OutputFormat = "pdf"
	FormatJPEG OutputFormat = "jpg"
)

type Profile struct {
	Name   string
	Layout LayoutType
	Format OutputFormat

	LogoPath    string
	CompanyName string
	NPWP        string

	// Landscape single-bill fields
	WaterTableTotalHeader string
	LeftInfoLines         [3]string
	ContactLines          [6]string

	// Small multi-bill fields
	DefaultServiceFee int
	BillLabelWidth    int
	WaterChargeLabel  string
	FixedFeeLabel     string
	DisclaimerEntity  string
	FooterNotice      string
}

func (p Profile) FileExtension() string {
	if p.Format == FormatJPEG {
		return ".jpg"
	}
	return ".pdf"
}

type SingleBillData struct {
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

type PaymentHeader struct {
	ByrNo     string
	ByrTgl    string
	KarNama   string
	PelNo     string
	PelNama   string
	PelAlamat string
	RekGol    string
	ByrAdm    string
}

type PaymentBillItem struct {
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
