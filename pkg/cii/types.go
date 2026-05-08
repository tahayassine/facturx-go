package cii

import "encoding/xml"

// Namespaces used in CII D16B (UN/CEFACT Cross Industry Invoice).
const (
	NSrsm  = "urn:un:unece:uncefact:data:standard:CrossIndustryInvoice:100"
	NSram  = "urn:un:unece:uncefact:data:standard:ReusableAggregateBusinessInformationEntity:100"
	NSqudt = "urn:un:unece:uncefact:data:standard:QualifiedDataType:100"
	NSudt  = "urn:un:unece:uncefact:data:standard:UnqualifiedDataType:100"
)

// CrossIndustryInvoice is the root CII document.
// Note: We use namespace URIs (not prefixes) in struct tags for proper
// Go encoding/xml unmarshal. The Encode function handles prefix output.
type CrossIndustryInvoice struct {
	XMLName                     xml.Name                    `xml:"CrossIndustryInvoice"`
	NSrsm                       string                      `xml:"xmlns:rsm,attr,omitempty"`
	NSram                       string                      `xml:"xmlns:ram,attr,omitempty"`
	NSqudt                      string                      `xml:"xmlns:qdt,attr,omitempty"`
	NSudt                       string                      `xml:"xmlns:udt,attr,omitempty"`
	ExchangedDocumentContext    ExchangedDocumentContext    `xml:"ExchangedDocumentContext"`
	ExchangedDocument           ExchangedDocument           `xml:"ExchangedDocument"`
	SupplyChainTradeTransaction SupplyChainTradeTransaction `xml:"SupplyChainTradeTransaction"`
}

// ExchangedDocumentContext contains BG-2 process control.
type ExchangedDocumentContext struct {
	BusinessProcessSpecifiedDocumentContextParameter *DocumentContextParameter `xml:"BusinessProcessSpecifiedDocumentContextParameter,omitempty"`
	GuidelineSpecifiedDocumentContextParameter       DocumentContextParameter  `xml:"GuidelineSpecifiedDocumentContextParameter"`
}

// DocumentContextParameter holds a single ID value.
type DocumentContextParameter struct {
	ID string `xml:"ID"`
}

// ExchangedDocument contains the invoice header.
type ExchangedDocument struct {
	ID            string   `xml:"ID"`
	TypeCode      string   `xml:"TypeCode"`
	IssueDateTime DateTime `xml:"IssueDateTime"`
	Notes         []Note   `xml:"IncludedNote,omitempty"`
}

// Note represents a free-text note.
type Note struct {
	Content     string `xml:"Content"`
	SubjectCode string `xml:"SubjectCode,omitempty"`
}

// DateTime wraps CII date format.
type DateTime struct {
	DateTimeString DateTimeString `xml:"DateTimeString"`
}

// DateTimeString holds a date value with format attribute.
type DateTimeString struct {
	Value  string `xml:",chardata"`
	Format string `xml:"format,attr"`
}

// SupplyChainTradeTransaction is the main invoice body.
type SupplyChainTradeTransaction struct {
	Lines                           []SupplyChainTradeLineItem `xml:"IncludedSupplyChainTradeLineItem,omitempty"`
	ApplicableHeaderTradeAgreement  HeaderTradeAgreement       `xml:"ApplicableHeaderTradeAgreement"`
	ApplicableHeaderTradeDelivery   HeaderTradeDelivery        `xml:"ApplicableHeaderTradeDelivery"`
	ApplicableHeaderTradeSettlement HeaderTradeSettlement      `xml:"ApplicableHeaderTradeSettlement"`
}

// --- Trade Agreement (BG-4 Seller, BG-7 Buyer, references) ---

// HeaderTradeAgreement maps seller/buyer and document references.
type HeaderTradeAgreement struct {
	BuyerReference                    string                         `xml:"BuyerReference,omitempty"`
	SellerTradeParty                  TradeParty                     `xml:"SellerTradeParty"`
	BuyerTradeParty                   TradeParty                     `xml:"BuyerTradeParty"`
	SellerTaxRepresentativeTradeParty *TradeParty                    `xml:"SellerTaxRepresentativeTradeParty,omitempty"`
	BuyerOrderReferencedDocument      *ReferencedDocument            `xml:"BuyerOrderReferencedDocument,omitempty"`
	SellerOrderReferencedDocument     *ReferencedDocument            `xml:"SellerOrderReferencedDocument,omitempty"`
	ContractReferencedDocument        *ReferencedDocument            `xml:"ContractReferencedDocument,omitempty"`
	AdditionalReferencedDocuments     []AdditionalReferencedDocument `xml:"AdditionalReferencedDocument,omitempty"`
	SpecifiedProcuringProject         *ProcuringProject              `xml:"SpecifiedProcuringProject,omitempty"`
}

// TradeParty represents a CII party (seller, buyer, payee, etc.).
type TradeParty struct {
	ID                         []IDType                `xml:"ID,omitempty"`
	GlobalID                   []IDType                `xml:"GlobalID,omitempty"`
	Name                       string                  `xml:"Name"`
	Description                string                  `xml:"Description,omitempty"`
	SpecifiedLegalOrganization *LegalOrganization      `xml:"SpecifiedLegalOrganization,omitempty"`
	DefinedTradeContact        *TradeContact           `xml:"DefinedTradeContact,omitempty"`
	PostalTradeAddress         TradeAddress            `xml:"PostalTradeAddress"`
	URIUniversalCommunication  *UniversalCommunication `xml:"URIUniversalCommunication,omitempty"`
	SpecifiedTaxRegistration   []TaxRegistration       `xml:"SpecifiedTaxRegistration,omitempty"`
}

// IDType is a typed identifier with optional schemeID.
type IDType struct {
	Value    string `xml:",chardata"`
	SchemeID string `xml:"schemeID,attr,omitempty"`
}

// LegalOrganization holds legal entity info.
type LegalOrganization struct {
	ID          *IDType `xml:"ID,omitempty"`
	TradingName string  `xml:"TradingBusinessName,omitempty"`
}

// TradeContact represents contact information.
type TradeContact struct {
	PersonName string                  `xml:"PersonName,omitempty"`
	Telephone  *UniversalCommunication `xml:"TelephoneUniversalCommunication,omitempty"`
	Email      *UniversalCommunication `xml:"EmailURIUniversalCommunication,omitempty"`
}

// UniversalCommunication holds a URI or phone number.
type UniversalCommunication struct {
	URIID    *IDType `xml:"URIID,omitempty"`
	Complete string  `xml:"CompleteNumber,omitempty"`
}

// TradeAddress represents a CII postal address.
type TradeAddress struct {
	PostcodeCode           string `xml:"PostcodeCode,omitempty"`
	LineOne                string `xml:"LineOne,omitempty"`
	LineTwo                string `xml:"LineTwo,omitempty"`
	LineThree              string `xml:"LineThree,omitempty"`
	CityName               string `xml:"CityName,omitempty"`
	CountryID              string `xml:"CountryID"`
	CountrySubDivisionName string `xml:"CountrySubDivisionName,omitempty"`
}

// TaxRegistration holds a tax ID (VAT number or other).
type TaxRegistration struct {
	ID IDType `xml:"ID"`
}

// ReferencedDocument is a simple document reference with an ID.
type ReferencedDocument struct {
	IssuerAssignedID string `xml:"IssuerAssignedID"`
}

// AdditionalReferencedDocument references a supporting document.
type AdditionalReferencedDocument struct {
	IssuerAssignedID       string        `xml:"IssuerAssignedID"`
	TypeCode               string        `xml:"TypeCode,omitempty"`
	Name                   string        `xml:"Name,omitempty"`
	URIID                  string        `xml:"URIID,omitempty"`
	AttachmentBinaryObject *BinaryObject `xml:"AttachmentBinaryObject,omitempty"`
}

// BinaryObject holds embedded binary content.
type BinaryObject struct {
	Value    []byte `xml:",chardata"`
	MimeCode string `xml:"mimeCode,attr,omitempty"`
	Filename string `xml:"filename,attr,omitempty"`
}

// ProcuringProject references a project.
type ProcuringProject struct {
	ID string `xml:"ID"`
}

// --- Trade Delivery (BG-13) ---

// HeaderTradeDelivery contains delivery info.
type HeaderTradeDelivery struct {
	ShipToTradeParty                  *TradeParty         `xml:"ShipToTradeParty,omitempty"`
	ActualDeliverySupplyChainEvent    *SupplyChainEvent   `xml:"ActualDeliverySupplyChainEvent,omitempty"`
	DespatchAdviceReferencedDocument  *ReferencedDocument `xml:"DespatchAdviceReferencedDocument,omitempty"`
	ReceivingAdviceReferencedDocument *ReferencedDocument `xml:"ReceivingAdviceReferencedDocument,omitempty"`
}

// SupplyChainEvent wraps a date.
type SupplyChainEvent struct {
	OccurrenceDateTime DateTime `xml:"OccurrenceDateTime"`
}

// --- Trade Settlement (BG-16, BG-20..BG-23) ---

// HeaderTradeSettlement contains payment, tax, and totals.
type HeaderTradeSettlement struct {
	CreditorReferenceID                             string                     `xml:"CreditorReferenceID,omitempty"`
	PaymentReference                                string                     `xml:"PaymentReference,omitempty"`
	TaxCurrencyCode                                 string                     `xml:"TaxCurrencyCode,omitempty"`
	InvoiceCurrencyCode                             string                     `xml:"InvoiceCurrencyCode"`
	PayeeTradeParty                                 *TradeParty                `xml:"PayeeTradeParty,omitempty"`
	SpecifiedTradeSettlementPaymentMeans            []PaymentMeans             `xml:"SpecifiedTradeSettlementPaymentMeans,omitempty"`
	ApplicableTradeTax                              []TradeTax                 `xml:"ApplicableTradeTax"`
	BillingSpecifiedPeriod                          *Period                    `xml:"BillingSpecifiedPeriod,omitempty"`
	SpecifiedTradeAllowanceCharge                   []TradeAllowanceCharge     `xml:"SpecifiedTradeAllowanceCharge,omitempty"`
	SpecifiedTradePaymentTerms                      *PaymentTerms              `xml:"SpecifiedTradePaymentTerms,omitempty"`
	SpecifiedTradeSettlementHeaderMonetarySummation MonetarySummation          `xml:"SpecifiedTradeSettlementHeaderMonetarySummation"`
	InvoiceReferencedDocument                       *InvoiceReferencedDocument `xml:"InvoiceReferencedDocument,omitempty"`
	ReceivableSpecifiedTradeAccountingAccount       *AccountingAccount         `xml:"ReceivableSpecifiedTradeAccountingAccount,omitempty"`
}

// PaymentMeans represents BG-16 payment method.
type PaymentMeans struct {
	TypeCode                                   string                `xml:"TypeCode"`
	Information                                string                `xml:"Information,omitempty"`
	ApplicableTradeSettlementFinancialCard     *FinancialCard        `xml:"ApplicableTradeSettlementFinancialCard,omitempty"`
	PayerPartyDebtorFinancialAccount           *FinancialAccount     `xml:"PayerPartyDebtorFinancialAccount,omitempty"`
	PayeePartyCreditorFinancialAccount         *FinancialAccount     `xml:"PayeePartyCreditorFinancialAccount,omitempty"`
	PayeeSpecifiedCreditorFinancialInstitution *FinancialInstitution `xml:"PayeeSpecifiedCreditorFinancialInstitution,omitempty"`
}

// FinancialCard represents BG-18.
type FinancialCard struct {
	ID             string `xml:"ID"`
	CardholderName string `xml:"CardholderName,omitempty"`
}

// FinancialAccount represents a bank account.
type FinancialAccount struct {
	IBANID        string `xml:"IBANID,omitempty"`
	AccountName   string `xml:"AccountName,omitempty"`
	ProprietaryID string `xml:"ProprietaryID,omitempty"`
}

// FinancialInstitution represents a bank.
type FinancialInstitution struct {
	BICID string `xml:"BICID"`
}

// TradeTax represents BG-23 VAT breakdown.
type TradeTax struct {
	CalculatedAmount      Amount    `xml:"CalculatedAmount"`
	TypeCode              string    `xml:"TypeCode"`
	ExemptionReason       string    `xml:"ExemptionReason,omitempty"`
	BasisAmount           Amount    `xml:"BasisAmount"`
	CategoryCode          string    `xml:"CategoryCode"`
	ExemptionReasonCode   string    `xml:"ExemptionReasonCode,omitempty"`
	TaxPointDate          *DateTime `xml:"TaxPointDate,omitempty"`
	DueDateTypeCode       string    `xml:"DueDateTypeCode,omitempty"`
	RateApplicablePercent string    `xml:"RateApplicablePercent,omitempty"`
}

// Period represents a date range.
type Period struct {
	StartDateTime *DateTime `xml:"StartDateTime,omitempty"`
	EndDateTime   *DateTime `xml:"EndDateTime,omitempty"`
}

// TradeAllowanceCharge represents BG-20/BG-21.
type TradeAllowanceCharge struct {
	ChargeIndicator    Indicator `xml:"ChargeIndicator"`
	CalculationPercent string    `xml:"CalculationPercent,omitempty"`
	BasisAmount        *Amount   `xml:"BasisAmount,omitempty"`
	ActualAmount       Amount    `xml:"ActualAmount"`
	ReasonCode         string    `xml:"ReasonCode,omitempty"`
	Reason             string    `xml:"Reason,omitempty"`
	CategoryTradeTax   *TradeTax `xml:"CategoryTradeTax,omitempty"`
}

// Indicator wraps a boolean for CII.
type Indicator struct {
	Indicator bool `xml:"Indicator"`
}

// PaymentTerms holds free-text payment terms.
type PaymentTerms struct {
	Description          string    `xml:"Description,omitempty"`
	DueDateDateTime      *DateTime `xml:"DueDateDateTime,omitempty"`
	DirectDebitMandateID string    `xml:"DirectDebitMandateID,omitempty"`
}

// MonetarySummation represents BG-22 document totals.
type MonetarySummation struct {
	LineTotalAmount      Amount           `xml:"LineTotalAmount"`
	ChargeTotalAmount    *Amount          `xml:"ChargeTotalAmount,omitempty"`
	AllowanceTotalAmount *Amount          `xml:"AllowanceTotalAmount,omitempty"`
	TaxBasisTotalAmount  Amount           `xml:"TaxBasisTotalAmount"`
	TaxTotalAmount       []TaxTotalAmount `xml:"TaxTotalAmount,omitempty"`
	RoundingAmount       *Amount          `xml:"RoundingAmount,omitempty"`
	GrandTotalAmount     Amount           `xml:"GrandTotalAmount"`
	TotalPrepaidAmount   *Amount          `xml:"TotalPrepaidAmount,omitempty"`
	DuePayableAmount     Amount           `xml:"DuePayableAmount"`
}

// TaxTotalAmount wraps a tax total with its currency.
type TaxTotalAmount struct {
	Amount     string `xml:",chardata"`
	CurrencyID string `xml:"currencyID,attr"`
}

// InvoiceReferencedDocument references a preceding invoice (BG-3).
type InvoiceReferencedDocument struct {
	IssuerAssignedID       string    `xml:"IssuerAssignedID"`
	FormattedIssueDateTime *DateTime `xml:"FormattedIssueDateTime,omitempty"`
}

// AccountingAccount holds BT-19 buyer accounting reference.
type AccountingAccount struct {
	ID string `xml:"ID"`
}

// Amount wraps a monetary value for CII (string to preserve precision).
type Amount struct {
	Value      string `xml:",chardata"`
	CurrencyID string `xml:"currencyID,attr,omitempty"`
}

// --- Line Items (BG-25) ---

// SupplyChainTradeLineItem represents one invoice line.
type SupplyChainTradeLineItem struct {
	AssociatedDocumentLineDocument LineDocument        `xml:"AssociatedDocumentLineDocument"`
	SpecifiedTradeProduct          TradeProduct        `xml:"SpecifiedTradeProduct"`
	SpecifiedLineTradeAgreement    LineTradeAgreement  `xml:"SpecifiedLineTradeAgreement"`
	SpecifiedLineTradeDelivery     LineTradeDelivery   `xml:"SpecifiedLineTradeDelivery"`
	SpecifiedLineTradeSettlement   LineTradeSettlement `xml:"SpecifiedLineTradeSettlement"`
}

// LineDocument identifies the line.
type LineDocument struct {
	LineID string `xml:"LineID"`
	Notes  []Note `xml:"IncludedNote,omitempty"`
}

// TradeProduct describes the invoiced item (BG-31).
type TradeProduct struct {
	GlobalID                        *IDType                 `xml:"GlobalID,omitempty"`
	SellerAssignedID                string                  `xml:"SellerAssignedID,omitempty"`
	BuyerAssignedID                 string                  `xml:"BuyerAssignedID,omitempty"`
	Name                            string                  `xml:"Name"`
	Description                     string                  `xml:"Description,omitempty"`
	ApplicableProductCharacteristic []ProductCharacteristic `xml:"ApplicableProductCharacteristic,omitempty"`
	DesignatedProductClassification []ProductClassification `xml:"DesignatedProductClassification,omitempty"`
	OriginTradeCountry              *TradeCountry           `xml:"OriginTradeCountry,omitempty"`
}

// ProductCharacteristic represents BG-32 item attribute.
type ProductCharacteristic struct {
	Description string `xml:"Description"`
	Value       string `xml:"Value"`
}

// ProductClassification represents BT-158.
type ProductClassification struct {
	ClassCode IDType `xml:"ClassCode"`
}

// TradeCountry holds a country code.
type TradeCountry struct {
	ID string `xml:"ID"`
}

// LineTradeAgreement contains price details (BG-29).
type LineTradeAgreement struct {
	BuyerOrderReferencedDocument *ReferencedDocument `xml:"BuyerOrderReferencedDocument,omitempty"`
	GrossPriceProductTradePrice  *TradePrice         `xml:"GrossPriceProductTradePrice,omitempty"`
	NetPriceProductTradePrice    TradePrice          `xml:"NetPriceProductTradePrice"`
}

// TradePrice holds a unit price.
type TradePrice struct {
	ChargeAmount                Amount                `xml:"ChargeAmount"`
	BasisQuantity               *Quantity             `xml:"BasisQuantity,omitempty"`
	AppliedTradeAllowanceCharge *TradeAllowanceCharge `xml:"AppliedTradeAllowanceCharge,omitempty"`
}

// Quantity wraps a numeric quantity with unit code.
type Quantity struct {
	Value    string `xml:",chardata"`
	UnitCode string `xml:"unitCode,attr"`
}

// LineTradeDelivery contains the invoiced quantity.
type LineTradeDelivery struct {
	BilledQuantity Quantity `xml:"BilledQuantity"`
}

// LineTradeSettlement contains line tax and totals.
type LineTradeSettlement struct {
	ApplicableTradeTax                            LineTradeTax                  `xml:"ApplicableTradeTax"`
	BillingSpecifiedPeriod                        *Period                       `xml:"BillingSpecifiedPeriod,omitempty"`
	SpecifiedTradeAllowanceCharge                 []TradeAllowanceCharge        `xml:"SpecifiedTradeAllowanceCharge,omitempty"`
	SpecifiedTradeSettlementLineMonetarySummation LineMonetarySummation         `xml:"SpecifiedTradeSettlementLineMonetarySummation"`
	AdditionalReferencedDocument                  *AdditionalReferencedDocument `xml:"AdditionalReferencedDocument,omitempty"`
	ReceivableSpecifiedTradeAccountingAccount     *AccountingAccount            `xml:"ReceivableSpecifiedTradeAccountingAccount,omitempty"`
}

// LineTradeTax holds line-level tax info (BG-30).
type LineTradeTax struct {
	TypeCode              string `xml:"TypeCode"`
	CategoryCode          string `xml:"CategoryCode"`
	RateApplicablePercent string `xml:"RateApplicablePercent,omitempty"`
}

// LineMonetarySummation holds line totals.
type LineMonetarySummation struct {
	LineTotalAmount Amount `xml:"LineTotalAmount"`
}
