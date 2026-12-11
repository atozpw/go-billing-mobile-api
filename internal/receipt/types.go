package receipt

type OutputFormat string

const (
	FormatPDF  OutputFormat = "pdf"
	FormatJPEG OutputFormat = "jpg"
)

type Profile struct {
	Name              string
	LogoPath          string
	CompanyName       string
	NPWP              string
	DefaultServiceFee int
	BillLabelWidth    int
	WaterChargeLabel  string
	FixedFeeLabel     string
	DisclaimerEntity  string
	FooterNotice      string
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
