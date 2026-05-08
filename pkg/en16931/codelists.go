package en16931

// InvoiceTypeCode represents UNTDID 1001 document type codes used in EN 16931.
type InvoiceTypeCode string

const (
	TypeCommercialInvoice    InvoiceTypeCode = "380"
	TypeCreditNote           InvoiceTypeCode = "381"
	TypeDebitNote            InvoiceTypeCode = "383"
	TypeCorrectedInvoice     InvoiceTypeCode = "384"
	TypePrepaymentInvoice    InvoiceTypeCode = "386"
	TypeSelfBilledInvoice    InvoiceTypeCode = "389"
	TypeSelfBilledCreditNote InvoiceTypeCode = "261"
	TypeInvoiceInfoForAcct   InvoiceTypeCode = "751"
)

// ValidInvoiceTypeCodes contains all valid EN 16931 invoice type codes.
var ValidInvoiceTypeCodes = map[InvoiceTypeCode]bool{
	TypeCommercialInvoice:    true,
	TypeCreditNote:           true,
	TypeDebitNote:            true,
	TypeCorrectedInvoice:     true,
	TypePrepaymentInvoice:    true,
	TypeSelfBilledInvoice:    true,
	TypeSelfBilledCreditNote: true,
	TypeInvoiceInfoForAcct:   true,
}

// TaxCategoryCode represents EN 16931 VAT category codes (UNCL 5305 subset).
type TaxCategoryCode string

const (
	TaxStandardRate    TaxCategoryCode = "S"  // Standard rate
	TaxZeroRate        TaxCategoryCode = "Z"  // Zero rated goods
	TaxExempt          TaxCategoryCode = "E"  // Exempt from tax
	TaxReverseCharge   TaxCategoryCode = "AE" // VAT reverse charge
	TaxIntraEU         TaxCategoryCode = "K"  // Intra-community supply
	TaxExportOutsideEU TaxCategoryCode = "G"  // Free export / outside EU
	TaxOutsideScope    TaxCategoryCode = "O"  // Services outside scope
	TaxCanaryIslands   TaxCategoryCode = "L"  // Canary Islands indirect tax (IGIC)
	TaxCeutaMelilla    TaxCategoryCode = "M"  // Tax for Ceuta and Melilla (IPSI)
)

// ValidTaxCategoryCodes contains all valid EN 16931 tax category codes.
var ValidTaxCategoryCodes = map[TaxCategoryCode]bool{
	TaxStandardRate:    true,
	TaxZeroRate:        true,
	TaxExempt:          true,
	TaxReverseCharge:   true,
	TaxIntraEU:         true,
	TaxExportOutsideEU: true,
	TaxOutsideScope:    true,
	TaxCanaryIslands:   true,
	TaxCeutaMelilla:    true,
}

// PaymentMeansCode represents UNTDID 4461 payment means codes.
type PaymentMeansCode string

const (
	PaymentCash              PaymentMeansCode = "10"
	PaymentCheque            PaymentMeansCode = "20"
	PaymentCreditTransfer    PaymentMeansCode = "30"
	PaymentDebitTransfer     PaymentMeansCode = "31"
	PaymentSEPACreditTrans   PaymentMeansCode = "58"
	PaymentSEPADirectDebit   PaymentMeansCode = "59"
	PaymentBankCard          PaymentMeansCode = "48"
	PaymentDirectDebit       PaymentMeansCode = "49"
	PaymentStandingAgreement PaymentMeansCode = "57"
	PaymentNotDefined        PaymentMeansCode = "1"
)

// CurrencyCode represents ISO 4217 currency codes.
type CurrencyCode string

const (
	EUR CurrencyCode = "EUR"
	USD CurrencyCode = "USD"
	GBP CurrencyCode = "GBP"
	CHF CurrencyCode = "CHF"
	CAD CurrencyCode = "CAD"
	JPY CurrencyCode = "JPY"
	SEK CurrencyCode = "SEK"
	NOK CurrencyCode = "NOK"
	DKK CurrencyCode = "DKK"
	PLN CurrencyCode = "PLN"
	CZK CurrencyCode = "CZK"
	HUF CurrencyCode = "HUF"
	RON CurrencyCode = "RON"
	BGN CurrencyCode = "BGN"
	HRK CurrencyCode = "HRK"
	ISK CurrencyCode = "ISK"
	TRY CurrencyCode = "TRY"
	AUD CurrencyCode = "AUD"
	NZD CurrencyCode = "NZD"
	CNY CurrencyCode = "CNY"
	INR CurrencyCode = "INR"
	BRL CurrencyCode = "BRL"
	ZAR CurrencyCode = "ZAR"
	MAD CurrencyCode = "MAD"
	TND CurrencyCode = "TND"
	XOF CurrencyCode = "XOF"
	XAF CurrencyCode = "XAF"
)

// ValidCurrencyCodes is the full set of ISO 4217 active codes.
// For brevity, we validate against format (3 uppercase letters)
// rather than listing all 180+ codes.

// CountryCode represents ISO 3166-1 alpha-2 country codes.
type CountryCode string

const (
	CountryFR CountryCode = "FR"
	CountryDE CountryCode = "DE"
	CountryBE CountryCode = "BE"
	CountryIT CountryCode = "IT"
	CountryES CountryCode = "ES"
	CountryNL CountryCode = "NL"
	CountryLU CountryCode = "LU"
	CountryPT CountryCode = "PT"
	CountryAT CountryCode = "AT"
	CountryGB CountryCode = "GB"
	CountryCH CountryCode = "CH"
	CountryUS CountryCode = "US"
	CountryIE CountryCode = "IE"
)

// UnitCode represents UNECE Recommendation 20 unit of measure codes.
type UnitCode string

const (
	UnitPiece       UnitCode = "C62" // One (piece)
	UnitHour        UnitCode = "HUR"
	UnitDay         UnitCode = "DAY"
	UnitMonth       UnitCode = "MON"
	UnitYear        UnitCode = "ANN"
	UnitKilogram    UnitCode = "KGM"
	UnitGram        UnitCode = "GRM"
	UnitMeter       UnitCode = "MTR"
	UnitKilometer   UnitCode = "KMT"
	UnitLiter       UnitCode = "LTR"
	UnitSquareMeter UnitCode = "MTK"
	UnitCubicMeter  UnitCode = "MTQ"
	UnitTonne       UnitCode = "TNE"
	UnitSet         UnitCode = "SET"
	UnitPack        UnitCode = "PK"
	UnitMinute      UnitCode = "MIN"
	UnitSecond      UnitCode = "SEC"
)

// French-specific VAT rates (in basis points: 2000 = 20.00%).
const (
	FRVATNormal       = 2000 // 20.00% - standard rate (taux normal)
	FRVATIntermediate = 1000 // 10.00% - intermediate rate (taux 10%)
	FRVATReduced      = 550  //  5.50% - reduced rate (taux reduit)
	FRVATSuperReduced = 210  //  2.10% - super reduced rate (taux particulier)
)
