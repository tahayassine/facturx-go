package en16931

import "time"

// Invoice represents the semantic model of an electronic invoice
// as defined by EN 16931-1. All formats (CII, UBL, Factur-X) convert
// to/from this canonical representation.
//
// Field references (BT-*) follow the EN 16931 Business Term numbering.
type Invoice struct {
	// BT-1: Invoice number — unique identifier assigned by the seller.
	Number string `json:"number"`

	// BT-2: Invoice issue date.
	IssueDate time.Time `json:"issue_date"`

	// BT-3: Invoice type code (UNTDID 1001).
	TypeCode InvoiceTypeCode `json:"type_code"`

	// BT-5: Invoice currency code (ISO 4217).
	CurrencyCode CurrencyCode `json:"currency_code"`

	// BT-6: VAT accounting currency code (optional, ISO 4217).
	TaxCurrencyCode CurrencyCode `json:"tax_currency_code,omitempty"`

	// BT-7: Tax point date (optional).
	TaxPointDate *time.Time `json:"tax_point_date,omitempty"`

	// BT-8: Value added tax point date code (optional, UNTDID 2005).
	TaxPointDateCode string `json:"tax_point_date_code,omitempty"`

	// BT-9: Payment due date (optional).
	DueDate *time.Time `json:"due_date,omitempty"`

	// BT-10: Buyer reference (optional).
	BuyerReference string `json:"buyer_reference,omitempty"`

	// BT-11: Project reference (optional).
	ProjectReference string `json:"project_reference,omitempty"`

	// BT-12: Contract reference (optional).
	ContractReference string `json:"contract_reference,omitempty"`

	// BT-13: Purchase order reference (optional).
	OrderReference string `json:"order_reference,omitempty"`

	// BT-14: Sales order reference (optional).
	SalesOrderReference string `json:"sales_order_reference,omitempty"`

	// BT-15: Receiving advice reference (optional).
	ReceivingAdviceReference string `json:"receiving_advice_reference,omitempty"`

	// BT-16: Despatch advice reference (optional).
	DespatchAdviceReference string `json:"despatch_advice_reference,omitempty"`

	// BT-17: Tender or lot reference (optional).
	TenderReference string `json:"tender_reference,omitempty"`

	// BT-18: Invoiced object identifier (optional).
	ObjectIdentifier string `json:"object_identifier,omitempty"`

	// BT-19: Buyer accounting reference (optional).
	AccountingCost string `json:"accounting_cost,omitempty"`

	// BT-20: Payment terms (optional, free text).
	PaymentTerms string `json:"payment_terms,omitempty"`

	// BT-21: Invoice note (optional).
	Notes []InvoiceNote `json:"notes,omitempty"`

	// BG-2: Process control.
	ProcessControl ProcessControl `json:"process_control"`

	// BG-3: Preceding invoice reference (optional).
	PrecedingInvoices []PrecedingInvoiceReference `json:"preceding_invoices,omitempty"`

	// BG-4: Seller.
	Seller Party `json:"seller"`

	// BG-7: Buyer.
	Buyer Party `json:"buyer"`

	// BG-10: Payee (optional, if different from seller).
	Payee *PayeeParty `json:"payee,omitempty"`

	// BG-11: Seller tax representative (optional).
	SellerTaxRepresentative *TaxRepresentative `json:"seller_tax_representative,omitempty"`

	// BG-13: Delivery information (optional).
	Delivery *Delivery `json:"delivery,omitempty"`

	// BG-16: Payment instructions (optional).
	PaymentInstructions *PaymentInstructions `json:"payment_instructions,omitempty"`

	// BG-20: Document level allowances (optional).
	Allowances []DocumentAllowanceCharge `json:"allowances,omitempty"`

	// BG-21: Document level charges (optional).
	Charges []DocumentAllowanceCharge `json:"charges,omitempty"`

	// BG-22: Document totals.
	Totals DocumentTotals `json:"totals"`

	// BG-23: VAT breakdown.
	TaxBreakdown []TaxBreakdown `json:"tax_breakdown"`

	// BG-24: Additional supporting documents (optional).
	AdditionalDocuments []AdditionalDocument `json:"additional_documents,omitempty"`

	// BG-25: Invoice lines.
	Lines []InvoiceLine `json:"lines"`
}

// InvoiceNote represents BT-21/BT-22: free-text note with optional subject code.
type InvoiceNote struct {
	// BT-21: Invoice note.
	Text string `json:"text"`

	// BT-22: Invoice note subject code (optional, UNTDID 4451).
	SubjectCode string `json:"subject_code,omitempty"`
}

// ProcessControl represents BG-2: business process and specification identifiers.
type ProcessControl struct {
	// BT-23: Business process type (optional, e.g. "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0").
	BusinessProcessType string `json:"business_process_type,omitempty"`

	// BT-24: Specification identifier (required, e.g. "urn:cen.eu:en16931:2017").
	SpecificationIdentifier string `json:"specification_identifier"`
}

// PrecedingInvoiceReference represents BG-3.
type PrecedingInvoiceReference struct {
	// BT-25: Preceding invoice number.
	Number string `json:"number"`

	// BT-26: Preceding invoice issue date (optional).
	IssueDate *time.Time `json:"issue_date,omitempty"`
}

// Party represents a business entity (BG-4 Seller / BG-7 Buyer).
type Party struct {
	// BT-27/BT-44: Party name.
	Name string `json:"name"`

	// BT-28/BT-45: Party trading name (optional).
	TradingName string `json:"trading_name,omitempty"`

	// BT-29/BT-46: Party identifier (optional).
	Identifiers []PartyIdentifier `json:"identifiers,omitempty"`

	// BT-30/BT-47: Party legal registration identifier (optional).
	LegalRegistrationID string `json:"legal_registration_id,omitempty"`

	// BT-30-1/BT-47-1: Scheme identifier for legal registration (optional).
	LegalRegistrationSchemeID string `json:"legal_registration_scheme_id,omitempty"`

	// BT-31/BT-48: VAT identifier (optional).
	VATIdentifier string `json:"vat_identifier,omitempty"`

	// BT-32: Seller tax registration identifier (optional, seller only).
	TaxRegistrationID string `json:"tax_registration_id,omitempty"`

	// BT-33/BT-49: Additional legal information (optional).
	AdditionalLegalInfo string `json:"additional_legal_info,omitempty"`

	// BT-34/BT-49: Electronic address.
	ElectronicAddress *ElectronicAddress `json:"electronic_address,omitempty"`

	// BG-5/BG-8: Postal address.
	Address PostalAddress `json:"address"`

	// BG-6/BG-9: Contact information (optional).
	Contact *Contact `json:"contact,omitempty"`
}

// PartyIdentifier represents a party identifier with optional scheme.
type PartyIdentifier struct {
	// BT-29/BT-46: Identifier value.
	ID string `json:"id"`

	// BT-29-1/BT-46-1: Scheme identifier (optional).
	SchemeID string `json:"scheme_id,omitempty"`
}

// ElectronicAddress represents BT-34/BT-49.
type ElectronicAddress struct {
	// BT-34/BT-49: Electronic address value.
	Address string `json:"address"`

	// BT-34-1/BT-49-1: Scheme identifier (e.g. "0192" for SIREN).
	SchemeID string `json:"scheme_id"`
}

// PostalAddress represents BG-5 (Seller) / BG-8 (Buyer) postal address.
type PostalAddress struct {
	// BT-35/BT-50: Address line 1 (optional).
	Line1 string `json:"line1,omitempty"`

	// BT-36/BT-51: Address line 2 (optional).
	Line2 string `json:"line2,omitempty"`

	// BT-162/BT-163: Address line 3 (optional).
	Line3 string `json:"line3,omitempty"`

	// BT-37/BT-52: City (optional).
	City string `json:"city,omitempty"`

	// BT-38/BT-53: Post code (optional).
	PostCode string `json:"post_code,omitempty"`

	// BT-39/BT-54: Country subdivision (optional).
	CountrySubdivision string `json:"country_subdivision,omitempty"`

	// BT-40/BT-55: Country code (ISO 3166-1 alpha-2).
	CountryCode CountryCode `json:"country_code"`
}

// Contact represents BG-6 (Seller) / BG-9 (Buyer) contact.
type Contact struct {
	// BT-41/BT-56: Contact point name (optional).
	Name string `json:"name,omitempty"`

	// BT-42/BT-57: Contact telephone number (optional).
	Telephone string `json:"telephone,omitempty"`

	// BT-43/BT-58: Contact email address (optional).
	Email string `json:"email,omitempty"`
}

// PayeeParty represents BG-10: payee when different from seller.
type PayeeParty struct {
	// BT-59: Payee name.
	Name string `json:"name"`

	// BT-60: Payee identifier (optional).
	Identifier *PartyIdentifier `json:"identifier,omitempty"`

	// BT-61: Payee legal registration identifier (optional).
	LegalRegistrationID string `json:"legal_registration_id,omitempty"`

	// BT-61-1: Scheme identifier (optional).
	LegalRegistrationSchemeID string `json:"legal_registration_scheme_id,omitempty"`
}

// TaxRepresentative represents BG-11: seller tax representative.
type TaxRepresentative struct {
	// BT-62: Tax representative name.
	Name string `json:"name"`

	// BT-63: Tax representative VAT identifier.
	VATIdentifier string `json:"vat_identifier"`

	// BG-12: Tax representative address.
	Address PostalAddress `json:"address"`
}

// Delivery represents BG-13: delivery information.
type Delivery struct {
	// BT-70: Deliver to party name (optional).
	Name string `json:"name,omitempty"`

	// BT-71: Deliver to location identifier (optional).
	LocationID string `json:"location_id,omitempty"`

	// BT-71-1: Location identifier scheme (optional).
	LocationSchemeID string `json:"location_scheme_id,omitempty"`

	// BT-72: Actual delivery date (optional).
	Date *time.Time `json:"date,omitempty"`

	// BG-14: Invoicing period (optional).
	Period *InvoicingPeriod `json:"period,omitempty"`

	// BG-15: Deliver to address (optional).
	Address *PostalAddress `json:"address,omitempty"`
}

// InvoicingPeriod represents BG-14.
type InvoicingPeriod struct {
	// BT-73: Start date (optional).
	StartDate *time.Time `json:"start_date,omitempty"`

	// BT-74: End date (optional).
	EndDate *time.Time `json:"end_date,omitempty"`
}

// PaymentInstructions represents BG-16.
type PaymentInstructions struct {
	// BT-81: Payment means type code (UNTDID 4461).
	TypeCode PaymentMeansCode `json:"type_code"`

	// BT-82: Payment means text (optional).
	Text string `json:"text,omitempty"`

	// BT-83: Remittance information (optional).
	RemittanceInformation string `json:"remittance_information,omitempty"`

	// BG-17: Credit transfer (optional).
	CreditTransfers []CreditTransfer `json:"credit_transfers,omitempty"`

	// BG-18: Payment card information (optional).
	PaymentCard *PaymentCard `json:"payment_card,omitempty"`

	// BG-19: Direct debit (optional).
	DirectDebit *DirectDebit `json:"direct_debit,omitempty"`
}

// CreditTransfer represents BG-17.
type CreditTransfer struct {
	// BT-84: Payment account identifier (IBAN).
	AccountID string `json:"account_id"`

	// BT-85: Payment account name (optional).
	AccountName string `json:"account_name,omitempty"`

	// BT-86: Payment service provider identifier (BIC, optional).
	ServiceProviderID string `json:"service_provider_id,omitempty"`
}

// PaymentCard represents BG-18.
type PaymentCard struct {
	// BT-87: Payment card primary account number.
	PAN string `json:"pan"`

	// BT-88: Payment card holder name (optional).
	HolderName string `json:"holder_name,omitempty"`
}

// DirectDebit represents BG-19.
type DirectDebit struct {
	// BT-89: Mandate reference identifier (optional).
	MandateReference string `json:"mandate_reference,omitempty"`

	// BT-90: Bank assigned creditor identifier (optional).
	CreditorID string `json:"creditor_id,omitempty"`

	// BT-91: Debited account identifier (optional).
	DebitAccountID string `json:"debit_account_id,omitempty"`
}

// DocumentAllowanceCharge represents BG-20 (allowance) or BG-21 (charge).
type DocumentAllowanceCharge struct {
	// Indicator: true = charge, false = allowance.
	IsCharge bool `json:"is_charge"`

	// BT-92/BT-99: Amount.
	Amount int64 `json:"amount"`

	// BT-93/BT-100: Base amount (optional).
	BaseAmount *int64 `json:"base_amount,omitempty"`

	// BT-94/BT-101: Percentage (optional, as basis points: 2000 = 20.00%).
	Percentage *int `json:"percentage,omitempty"`

	// BT-95/BT-104: VAT category code.
	TaxCategoryCode TaxCategoryCode `json:"tax_category_code"`

	// BT-96/BT-103: VAT rate (basis points: 2000 = 20.00%).
	TaxRate int `json:"tax_rate"`

	// BT-97/BT-105: Reason (optional, free text).
	Reason string `json:"reason,omitempty"`

	// BT-98/BT-105: Reason code (optional, UNTDID 5189 for allowances, 7161 for charges).
	ReasonCode string `json:"reason_code,omitempty"`
}

// DocumentTotals represents BG-22.
type DocumentTotals struct {
	// BT-106: Sum of invoice line net amounts (in cents).
	LineTotalAmount int64 `json:"line_total_amount"`

	// BT-107: Sum of allowances on document level (in cents, optional).
	AllowanceTotalAmount int64 `json:"allowance_total_amount,omitempty"`

	// BT-108: Sum of charges on document level (in cents, optional).
	ChargeTotalAmount int64 `json:"charge_total_amount,omitempty"`

	// BT-109: Invoice total amount without VAT (in cents).
	TaxExclusiveAmount int64 `json:"tax_exclusive_amount"`

	// BT-110: Invoice total VAT amount (in cents).
	TaxAmount int64 `json:"tax_amount"`

	// BT-111: Invoice total VAT amount in accounting currency (in cents, optional).
	TaxAmountCurrency int64 `json:"tax_amount_currency,omitempty"`

	// BT-112: Invoice total amount with VAT (in cents).
	TaxInclusiveAmount int64 `json:"tax_inclusive_amount"`

	// BT-113: Paid amount (in cents, optional).
	PrepaidAmount int64 `json:"prepaid_amount,omitempty"`

	// BT-114: Rounding amount (in cents, optional).
	RoundingAmount int64 `json:"rounding_amount,omitempty"`

	// BT-115: Amount due for payment (in cents).
	DueAmount int64 `json:"due_amount"`
}

// TaxBreakdown represents BG-23: one line of the VAT breakdown.
type TaxBreakdown struct {
	// BT-116: VAT category taxable amount (in cents).
	TaxableAmount int64 `json:"taxable_amount"`

	// BT-117: VAT category tax amount (in cents).
	TaxAmount int64 `json:"tax_amount"`

	// BT-118: VAT category code.
	CategoryCode TaxCategoryCode `json:"category_code"`

	// BT-119: VAT category rate (basis points: 2000 = 20.00%).
	Rate int `json:"rate"`

	// BT-120: VAT exemption reason text (optional).
	ExemptionReason string `json:"exemption_reason,omitempty"`

	// BT-121: VAT exemption reason code (optional, VATEX code).
	ExemptionReasonCode string `json:"exemption_reason_code,omitempty"`
}

// AdditionalDocument represents BG-24.
type AdditionalDocument struct {
	// BT-122: Supporting document reference.
	ID string `json:"id"`

	// BT-123: Supporting document description (optional).
	Description string `json:"description,omitempty"`

	// BT-124: External document location (URI, optional).
	Location string `json:"location,omitempty"`

	// BT-125: Attached document (optional, base64-encoded).
	Content []byte `json:"content,omitempty"`

	// BT-125-1: Attached document MIME code (optional).
	MIMECode string `json:"mime_code,omitempty"`

	// BT-125-2: Attached document filename (optional).
	Filename string `json:"filename,omitempty"`
}

// InvoiceLine represents BG-25.
type InvoiceLine struct {
	// BT-126: Invoice line identifier.
	ID string `json:"id"`

	// BT-127: Invoice line note (optional).
	Note string `json:"note,omitempty"`

	// BT-128: Invoice line object identifier (optional).
	ObjectID string `json:"object_id,omitempty"`

	// BT-128-1: Object identifier scheme (optional).
	ObjectSchemeID string `json:"object_scheme_id,omitempty"`

	// BT-129: Invoiced quantity.
	Quantity Decimal `json:"quantity"`

	// BT-130: Invoiced quantity unit of measure code (UNECE Rec 20).
	UnitCode UnitCode `json:"unit_code"`

	// BT-131: Invoice line net amount (in cents).
	NetAmount int64 `json:"net_amount"`

	// BT-132: Referenced purchase order line reference (optional).
	OrderLineReference string `json:"order_line_reference,omitempty"`

	// BT-133: Invoice line buyer accounting reference (optional).
	AccountingCost string `json:"accounting_cost,omitempty"`

	// BG-26: Invoice line period (optional).
	Period *InvoicingPeriod `json:"period,omitempty"`

	// BG-27: Invoice line allowances (optional).
	Allowances []LineAllowanceCharge `json:"allowances,omitempty"`

	// BG-28: Invoice line charges (optional).
	Charges []LineAllowanceCharge `json:"charges,omitempty"`

	// BG-29: Price details.
	Price PriceDetails `json:"price"`

	// BG-30: Line VAT information.
	Tax LineTax `json:"tax"`

	// BG-31: Item information.
	Item ItemInfo `json:"item"`
}

// LineAllowanceCharge represents BG-27 (allowance) or BG-28 (charge).
type LineAllowanceCharge struct {
	IsCharge   bool   `json:"is_charge"`
	Amount     int64  `json:"amount"`
	BaseAmount *int64 `json:"base_amount,omitempty"`
	Percentage *int   `json:"percentage,omitempty"`
	Reason     string `json:"reason,omitempty"`
	ReasonCode string `json:"reason_code,omitempty"`
}

// PriceDetails represents BG-29.
type PriceDetails struct {
	// BT-146: Item net price (in cents).
	NetPrice int64 `json:"net_price"`

	// BT-147: Item price discount (in cents, optional).
	Discount int64 `json:"discount,omitempty"`

	// BT-148: Item gross price (in cents, optional).
	GrossPrice int64 `json:"gross_price,omitempty"`

	// BT-149: Item price base quantity (optional, default 1).
	BaseQuantity Decimal `json:"base_quantity,omitempty"`

	// BT-150: Item price base quantity unit of measure code (optional).
	BaseQuantityUnitCode UnitCode `json:"base_quantity_unit_code,omitempty"`
}

// LineTax represents BG-30.
type LineTax struct {
	// BT-151: Invoiced item VAT category code.
	CategoryCode TaxCategoryCode `json:"category_code"`

	// BT-152: Invoiced item VAT rate (basis points: 2000 = 20.00%).
	Rate int `json:"rate"`
}

// ItemInfo represents BG-31: item information.
type ItemInfo struct {
	// BT-153: Item name.
	Name string `json:"name"`

	// BT-154: Item description (optional).
	Description string `json:"description,omitempty"`

	// BT-155: Item seller's identifier (optional).
	SellerID string `json:"seller_id,omitempty"`

	// BT-156: Item buyer's identifier (optional).
	BuyerID string `json:"buyer_id,omitempty"`

	// BT-157: Item standard identifier (optional).
	StandardID string `json:"standard_id,omitempty"`

	// BT-157-1: Item standard identifier scheme (optional, e.g. "0160" for GTIN).
	StandardSchemeID string `json:"standard_scheme_id,omitempty"`

	// BT-158: Item classification identifiers (optional).
	ClassificationIDs []ItemClassification `json:"classification_ids,omitempty"`

	// BT-159: Item country of origin (optional, ISO 3166-1 alpha-2).
	CountryOfOrigin CountryCode `json:"country_of_origin,omitempty"`

	// BG-32: Item attributes (optional).
	Attributes []ItemAttribute `json:"attributes,omitempty"`
}

// ItemClassification represents BT-158.
type ItemClassification struct {
	ID       string `json:"id"`
	SchemeID string `json:"scheme_id"`
	Version  string `json:"version,omitempty"`
}

// ItemAttribute represents BG-32.
type ItemAttribute struct {
	// BT-160: Item attribute name.
	Name string `json:"name"`

	// BT-161: Item attribute value.
	Value string `json:"value"`
}

// Decimal is a fixed-point decimal stored as a string to avoid floating point issues.
// Examples: "1", "1.5", "100.0000"
type Decimal string

// String returns the decimal as a string.
func (d Decimal) String() string {
	return string(d)
}
