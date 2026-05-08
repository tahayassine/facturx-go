package ubl

import "encoding/xml"

// Namespaces used in UBL 2.1 Invoice.
const (
	NSInvoice = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
	NSCAC     = "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
	NSCBC     = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
	NSCEC     = "urn:oasis:names:specification:ubl:schema:xsd:CommonExtensionComponents-2"
)

// Invoice is the UBL 2.1 root document.
type Invoice struct {
	XMLName xml.Name `xml:"Invoice"`
	NS      string   `xml:"xmlns,attr"`
	NSCAC   string   `xml:"xmlns:cac,attr"`
	NSCBC   string   `xml:"xmlns:cbc,attr"`
	NSCEC   string   `xml:"xmlns:ext,attr,omitempty"`

	CustomizationID      string   `xml:"cbc:CustomizationID"`
	ProfileID            string   `xml:"cbc:ProfileID,omitempty"`
	ID                   string   `xml:"cbc:ID"`
	IssueDate            string   `xml:"cbc:IssueDate"`
	DueDate              string   `xml:"cbc:DueDate,omitempty"`
	InvoiceTypeCode      string   `xml:"cbc:InvoiceTypeCode"`
	Note                 []string `xml:"cbc:Note,omitempty"`
	TaxPointDate         string   `xml:"cbc:TaxPointDate,omitempty"`
	DocumentCurrencyCode string   `xml:"cbc:DocumentCurrencyCode"`
	TaxCurrencyCode      string   `xml:"cbc:TaxCurrencyCode,omitempty"`
	AccountingCost       string   `xml:"cbc:AccountingCost,omitempty"`
	BuyerReference       string   `xml:"cbc:BuyerReference,omitempty"`

	InvoicePeriod               *Period                       `xml:"cac:InvoicePeriod,omitempty"`
	OrderReference              *OrderReference               `xml:"cac:OrderReference,omitempty"`
	BillingReference            []BillingReference            `xml:"cac:BillingReference,omitempty"`
	DespatchDocumentReference   *DocumentReference            `xml:"cac:DespatchDocumentReference,omitempty"`
	ReceiptDocumentReference    *DocumentReference            `xml:"cac:ReceiptDocumentReference,omitempty"`
	OriginatorDocumentReference *DocumentReference            `xml:"cac:OriginatorDocumentReference,omitempty"`
	ContractDocumentReference   *DocumentReference            `xml:"cac:ContractDocumentReference,omitempty"`
	AdditionalDocumentReference []AdditionalDocumentReference `xml:"cac:AdditionalDocumentReference,omitempty"`
	ProjectReference            *ProjectReference             `xml:"cac:ProjectReference,omitempty"`

	AccountingSupplierParty AccountingParty `xml:"cac:AccountingSupplierParty"`
	AccountingCustomerParty AccountingParty `xml:"cac:AccountingCustomerParty"`
	PayeeParty              *Party          `xml:"cac:PayeeParty,omitempty"`
	TaxRepresentativeParty  *Party          `xml:"cac:TaxRepresentativeParty,omitempty"`

	Delivery           *Delivery         `xml:"cac:Delivery,omitempty"`
	PaymentMeans       []PaymentMeans    `xml:"cac:PaymentMeans,omitempty"`
	PaymentTerms       *PaymentTerms     `xml:"cac:PaymentTerms,omitempty"`
	AllowanceCharge    []AllowanceCharge `xml:"cac:AllowanceCharge,omitempty"`
	TaxTotal           []TaxTotal        `xml:"cac:TaxTotal"`
	LegalMonetaryTotal MonetaryTotal     `xml:"cac:LegalMonetaryTotal"`
	InvoiceLine        []InvoiceLine     `xml:"cac:InvoiceLine"`
}

// Period represents a date range.
type Period struct {
	StartDate       string `xml:"cbc:StartDate,omitempty"`
	EndDate         string `xml:"cbc:EndDate,omitempty"`
	DescriptionCode string `xml:"cbc:DescriptionCode,omitempty"`
}

// OrderReference holds a purchase order reference.
type OrderReference struct {
	ID           string `xml:"cbc:ID"`
	SalesOrderID string `xml:"cbc:SalesOrderID,omitempty"`
}

// BillingReference references a preceding invoice.
type BillingReference struct {
	InvoiceDocumentReference DocumentReference `xml:"cac:InvoiceDocumentReference"`
}

// DocumentReference is a simple document reference.
type DocumentReference struct {
	ID        string `xml:"cbc:ID"`
	IssueDate string `xml:"cbc:IssueDate,omitempty"`
}

// AdditionalDocumentReference holds supporting documents.
type AdditionalDocumentReference struct {
	ID                  string      `xml:"cbc:ID"`
	DocumentTypeCode    string      `xml:"cbc:DocumentTypeCode,omitempty"`
	DocumentDescription string      `xml:"cbc:DocumentDescription,omitempty"`
	Attachment          *Attachment `xml:"cac:Attachment,omitempty"`
}

// Attachment holds embedded or external content.
type Attachment struct {
	EmbeddedDocumentBinaryObject *BinaryObject      `xml:"cbc:EmbeddedDocumentBinaryObject,omitempty"`
	ExternalReference            *ExternalReference `xml:"cac:ExternalReference,omitempty"`
}

// BinaryObject holds base64 content.
type BinaryObject struct {
	Value    []byte `xml:",chardata"`
	MimeCode string `xml:"mimeCode,attr,omitempty"`
	Filename string `xml:"filename,attr,omitempty"`
}

// ExternalReference holds a URI.
type ExternalReference struct {
	URI string `xml:"cbc:URI"`
}

// ProjectReference holds a project ID.
type ProjectReference struct {
	ID string `xml:"cbc:ID"`
}

// AccountingParty wraps a Party for supplier/customer.
type AccountingParty struct {
	Party Party `xml:"cac:Party"`
}

// Party represents a UBL party.
type Party struct {
	EndpointID          *IDWithScheme         `xml:"cbc:EndpointID,omitempty"`
	PartyIdentification []PartyIdentification `xml:"cac:PartyIdentification,omitempty"`
	PartyName           *PartyName            `xml:"cac:PartyName,omitempty"`
	PostalAddress       Address               `xml:"cac:PostalAddress"`
	PartyTaxScheme      []PartyTaxScheme      `xml:"cac:PartyTaxScheme,omitempty"`
	PartyLegalEntity    *PartyLegalEntity     `xml:"cac:PartyLegalEntity,omitempty"`
	Contact             *Contact              `xml:"cac:Contact,omitempty"`
}

// IDWithScheme is an ID with schemeID attribute.
type IDWithScheme struct {
	Value    string `xml:",chardata"`
	SchemeID string `xml:"schemeID,attr,omitempty"`
}

// PartyIdentification holds a party ID.
type PartyIdentification struct {
	ID IDWithScheme `xml:"cbc:ID"`
}

// PartyName holds a party name.
type PartyName struct {
	Name string `xml:"cbc:Name"`
}

// Address represents a UBL postal address.
type Address struct {
	StreetName           string        `xml:"cbc:StreetName,omitempty"`
	AdditionalStreetName string        `xml:"cbc:AdditionalStreetName,omitempty"`
	CityName             string        `xml:"cbc:CityName,omitempty"`
	PostalZone           string        `xml:"cbc:PostalZone,omitempty"`
	CountrySubentity     string        `xml:"cbc:CountrySubentity,omitempty"`
	AddressLine          []AddressLine `xml:"cac:AddressLine,omitempty"`
	Country              Country       `xml:"cac:Country"`
}

// AddressLine holds a third address line.
type AddressLine struct {
	Line string `xml:"cbc:Line"`
}

// Country holds a country code.
type Country struct {
	IdentificationCode string `xml:"cbc:IdentificationCode"`
}

// PartyTaxScheme holds VAT registration info.
type PartyTaxScheme struct {
	CompanyID string    `xml:"cbc:CompanyID,omitempty"`
	TaxScheme TaxScheme `xml:"cac:TaxScheme"`
}

// TaxScheme identifies a tax scheme.
type TaxScheme struct {
	ID string `xml:"cbc:ID"`
}

// PartyLegalEntity holds legal registration info.
type PartyLegalEntity struct {
	RegistrationName string        `xml:"cbc:RegistrationName"`
	CompanyID        *IDWithScheme `xml:"cbc:CompanyID,omitempty"`
	CompanyLegalForm string        `xml:"cbc:CompanyLegalForm,omitempty"`
}

// Contact holds contact details.
type Contact struct {
	Name           string `xml:"cbc:Name,omitempty"`
	Telephone      string `xml:"cbc:Telephone,omitempty"`
	ElectronicMail string `xml:"cbc:ElectronicMail,omitempty"`
}

// Delivery holds delivery information.
type Delivery struct {
	ActualDeliveryDate string            `xml:"cbc:ActualDeliveryDate,omitempty"`
	DeliveryLocation   *DeliveryLocation `xml:"cac:DeliveryLocation,omitempty"`
	DeliveryParty      *DeliveryParty    `xml:"cac:DeliveryParty,omitempty"`
}

// DeliveryLocation holds a delivery address.
type DeliveryLocation struct {
	ID      *IDWithScheme `xml:"cbc:ID,omitempty"`
	Address *Address      `xml:"cac:Address,omitempty"`
}

// DeliveryParty holds deliver-to party name.
type DeliveryParty struct {
	PartyName PartyName `xml:"cac:PartyName"`
}

// PaymentMeans represents BG-16.
type PaymentMeans struct {
	PaymentMeansCode      string            `xml:"cbc:PaymentMeansCode"`
	InstructionNote       string            `xml:"cbc:InstructionNote,omitempty"`
	PaymentID             string            `xml:"cbc:PaymentID,omitempty"`
	CardAccount           *CardAccount      `xml:"cac:CardAccount,omitempty"`
	PayeeFinancialAccount *FinancialAccount `xml:"cac:PayeeFinancialAccount,omitempty"`
	PaymentMandate        *PaymentMandate   `xml:"cac:PaymentMandate,omitempty"`
}

// CardAccount holds payment card info.
type CardAccount struct {
	PrimaryAccountNumberID string `xml:"cbc:PrimaryAccountNumberID"`
	HolderName             string `xml:"cbc:HolderName,omitempty"`
	NetworkID              string `xml:"cbc:NetworkID"`
}

// FinancialAccount holds bank account info.
type FinancialAccount struct {
	ID                         string                      `xml:"cbc:ID"`
	Name                       string                      `xml:"cbc:Name,omitempty"`
	FinancialInstitutionBranch *FinancialInstitutionBranch `xml:"cac:FinancialInstitutionBranch,omitempty"`
}

// FinancialInstitutionBranch holds BIC.
type FinancialInstitutionBranch struct {
	ID string `xml:"cbc:ID"`
}

// PaymentMandate holds direct debit info.
type PaymentMandate struct {
	ID                    string            `xml:"cbc:ID,omitempty"`
	PayerFinancialAccount *FinancialAccount `xml:"cac:PayerFinancialAccount,omitempty"`
}

// PaymentTerms holds free-text payment terms.
type PaymentTerms struct {
	Note string `xml:"cbc:Note"`
}

// AllowanceCharge represents a document level allowance or charge.
type AllowanceCharge struct {
	ChargeIndicator           string      `xml:"cbc:ChargeIndicator"`
	AllowanceChargeReasonCode string      `xml:"cbc:AllowanceChargeReasonCode,omitempty"`
	AllowanceChargeReason     string      `xml:"cbc:AllowanceChargeReason,omitempty"`
	MultiplierFactorNumeric   string      `xml:"cbc:MultiplierFactorNumeric,omitempty"`
	Amount                    Amount      `xml:"cbc:Amount"`
	BaseAmount                *Amount     `xml:"cbc:BaseAmount,omitempty"`
	TaxCategory               TaxCategory `xml:"cac:TaxCategory"`
}

// TaxCategory holds VAT category info.
type TaxCategory struct {
	ID                     string    `xml:"cbc:ID"`
	Percent                string    `xml:"cbc:Percent,omitempty"`
	TaxExemptionReasonCode string    `xml:"cbc:TaxExemptionReasonCode,omitempty"`
	TaxExemptionReason     string    `xml:"cbc:TaxExemptionReason,omitempty"`
	TaxScheme              TaxScheme `xml:"cac:TaxScheme"`
}

// TaxTotal holds the VAT total for the invoice.
type TaxTotal struct {
	TaxAmount   Amount        `xml:"cbc:TaxAmount"`
	TaxSubtotal []TaxSubtotal `xml:"cac:TaxSubtotal,omitempty"`
}

// TaxSubtotal is one line of the VAT breakdown.
type TaxSubtotal struct {
	TaxableAmount Amount      `xml:"cbc:TaxableAmount"`
	TaxAmount     Amount      `xml:"cbc:TaxAmount"`
	TaxCategory   TaxCategory `xml:"cac:TaxCategory"`
}

// MonetaryTotal holds BG-22 document totals.
type MonetaryTotal struct {
	LineExtensionAmount   Amount  `xml:"cbc:LineExtensionAmount"`
	TaxExclusiveAmount    Amount  `xml:"cbc:TaxExclusiveAmount"`
	TaxInclusiveAmount    Amount  `xml:"cbc:TaxInclusiveAmount"`
	AllowanceTotalAmount  *Amount `xml:"cbc:AllowanceTotalAmount,omitempty"`
	ChargeTotalAmount     *Amount `xml:"cbc:ChargeTotalAmount,omitempty"`
	PrepaidAmount         *Amount `xml:"cbc:PrepaidAmount,omitempty"`
	PayableRoundingAmount *Amount `xml:"cbc:PayableRoundingAmount,omitempty"`
	PayableAmount         Amount  `xml:"cbc:PayableAmount"`
}

// InvoiceLine represents one line item.
type InvoiceLine struct {
	ID                  string              `xml:"cbc:ID"`
	Note                string              `xml:"cbc:Note,omitempty"`
	InvoicedQuantity    Quantity            `xml:"cbc:InvoicedQuantity"`
	LineExtensionAmount Amount              `xml:"cbc:LineExtensionAmount"`
	AccountingCost      string              `xml:"cbc:AccountingCost,omitempty"`
	InvoicePeriod       *Period             `xml:"cac:InvoicePeriod,omitempty"`
	OrderLineReference  *OrderLineReference `xml:"cac:OrderLineReference,omitempty"`
	DocumentReference   *DocumentReference  `xml:"cac:DocumentReference,omitempty"`
	AllowanceCharge     []AllowanceCharge   `xml:"cac:AllowanceCharge,omitempty"`
	Item                Item                `xml:"cac:Item"`
	Price               Price               `xml:"cac:Price"`
}

// OrderLineReference references a purchase order line.
type OrderLineReference struct {
	LineID string `xml:"cbc:LineID"`
}

// Item describes the invoiced item.
type Item struct {
	Description                string                    `xml:"cbc:Description,omitempty"`
	Name                       string                    `xml:"cbc:Name"`
	BuyersItemIdentification   *ItemIdentification       `xml:"cac:BuyersItemIdentification,omitempty"`
	SellersItemIdentification  *ItemIdentification       `xml:"cac:SellersItemIdentification,omitempty"`
	StandardItemIdentification *IDWithSchemeContainer    `xml:"cac:StandardItemIdentification,omitempty"`
	OriginCountry              *Country                  `xml:"cac:OriginCountry,omitempty"`
	CommodityClassification    []CommodityClassification `xml:"cac:CommodityClassification,omitempty"`
	ClassifiedTaxCategory      TaxCategory               `xml:"cac:ClassifiedTaxCategory"`
	AdditionalItemProperty     []AdditionalItemProperty  `xml:"cac:AdditionalItemProperty,omitempty"`
}

// ItemIdentification holds an item ID.
type ItemIdentification struct {
	ID string `xml:"cbc:ID"`
}

// IDWithSchemeContainer wraps IDWithScheme in an element.
type IDWithSchemeContainer struct {
	ID IDWithScheme `xml:"cbc:ID"`
}

// CommodityClassification holds item classification.
type CommodityClassification struct {
	ItemClassificationCode IDWithScheme `xml:"cbc:ItemClassificationCode"`
}

// AdditionalItemProperty holds item attributes.
type AdditionalItemProperty struct {
	Name  string `xml:"cbc:Name"`
	Value string `xml:"cbc:Value"`
}

// Price holds unit price details.
type Price struct {
	PriceAmount     Amount           `xml:"cbc:PriceAmount"`
	BaseQuantity    *Quantity        `xml:"cbc:BaseQuantity,omitempty"`
	AllowanceCharge *AllowanceCharge `xml:"cac:AllowanceCharge,omitempty"`
}

// Amount wraps a monetary value.
type Amount struct {
	Value      string `xml:",chardata"`
	CurrencyID string `xml:"currencyID,attr"`
}

// Quantity wraps a numeric quantity.
type Quantity struct {
	Value    string `xml:",chardata"`
	UnitCode string `xml:"unitCode,attr"`
}
