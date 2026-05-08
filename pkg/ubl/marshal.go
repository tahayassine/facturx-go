package ubl

import (
	"encoding/xml"
	"fmt"
	"strconv"

	"github.com/tahayassine/facturx-go/pkg/en16931"
)

// Encode converts an EN 16931 Invoice to UBL 2.1 XML bytes.
func Encode(inv *en16931.Invoice) ([]byte, error) {
	doc, err := toUBL(inv)
	if err != nil {
		return nil, err
	}
	output, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("ubl: marshal XML: %w", err)
	}
	return append([]byte(xml.Header), output...), nil
}

func toUBL(inv *en16931.Invoice) (*Invoice, error) {
	currency := string(inv.CurrencyCode)

	doc := &Invoice{
		NS:    NSInvoice,
		NSCAC: NSCAC,
		NSCBC: NSCBC,

		CustomizationID:      inv.ProcessControl.SpecificationIdentifier,
		ProfileID:            inv.ProcessControl.BusinessProcessType,
		ID:                   inv.Number,
		IssueDate:            inv.IssueDate.Format("2006-01-02"),
		InvoiceTypeCode:      string(inv.TypeCode),
		DocumentCurrencyCode: currency,
		BuyerReference:       inv.BuyerReference,
		AccountingCost:       inv.AccountingCost,
	}

	if inv.DueDate != nil {
		doc.DueDate = inv.DueDate.Format("2006-01-02")
	}
	if inv.TaxPointDate != nil {
		doc.TaxPointDate = inv.TaxPointDate.Format("2006-01-02")
	}
	if inv.TaxCurrencyCode != "" {
		doc.TaxCurrencyCode = string(inv.TaxCurrencyCode)
	}

	for _, n := range inv.Notes {
		doc.Note = append(doc.Note, n.Text)
	}

	if inv.OrderReference != "" || inv.SalesOrderReference != "" {
		doc.OrderReference = &OrderReference{
			ID:           inv.OrderReference,
			SalesOrderID: inv.SalesOrderReference,
		}
	}
	if inv.ContractReference != "" {
		doc.ContractDocumentReference = &DocumentReference{ID: inv.ContractReference}
	}
	if inv.ProjectReference != "" {
		doc.ProjectReference = &ProjectReference{ID: inv.ProjectReference}
	}
	if inv.DespatchAdviceReference != "" {
		doc.DespatchDocumentReference = &DocumentReference{ID: inv.DespatchAdviceReference}
	}
	if inv.ReceivingAdviceReference != "" {
		doc.ReceiptDocumentReference = &DocumentReference{ID: inv.ReceivingAdviceReference}
	}

	for _, ref := range inv.PrecedingInvoices {
		br := BillingReference{
			InvoiceDocumentReference: DocumentReference{ID: ref.Number},
		}
		if ref.IssueDate != nil {
			br.InvoiceDocumentReference.IssueDate = ref.IssueDate.Format("2006-01-02")
		}
		doc.BillingReference = append(doc.BillingReference, br)
	}

	doc.AccountingSupplierParty = AccountingParty{Party: partyToUBL(inv.Seller)}
	doc.AccountingCustomerParty = AccountingParty{Party: partyToUBL(inv.Buyer)}

	if inv.Payee != nil {
		p := Party{}
		p.PartyLegalEntity = &PartyLegalEntity{RegistrationName: inv.Payee.Name}
		if inv.Payee.LegalRegistrationID != "" {
			p.PartyLegalEntity.CompanyID = &IDWithScheme{
				Value:    inv.Payee.LegalRegistrationID,
				SchemeID: inv.Payee.LegalRegistrationSchemeID,
			}
		}
		if inv.Payee.Identifier != nil {
			p.PartyIdentification = []PartyIdentification{{
				ID: IDWithScheme{Value: inv.Payee.Identifier.ID, SchemeID: inv.Payee.Identifier.SchemeID},
			}}
		}
		doc.PayeeParty = &p
	}

	if inv.SellerTaxRepresentative != nil {
		p := Party{
			PostalAddress: addressToUBL(inv.SellerTaxRepresentative.Address),
		}
		p.PartyLegalEntity = &PartyLegalEntity{RegistrationName: inv.SellerTaxRepresentative.Name}
		p.PartyTaxScheme = []PartyTaxScheme{{
			CompanyID: inv.SellerTaxRepresentative.VATIdentifier,
			TaxScheme: TaxScheme{ID: "VAT"},
		}}
		doc.TaxRepresentativeParty = &p
	}

	if inv.Delivery != nil {
		d := &Delivery{}
		if inv.Delivery.Date != nil {
			d.ActualDeliveryDate = inv.Delivery.Date.Format("2006-01-02")
		}
		if inv.Delivery.Name != "" {
			d.DeliveryParty = &DeliveryParty{PartyName: PartyName{Name: inv.Delivery.Name}}
		}
		if inv.Delivery.Address != nil || inv.Delivery.LocationID != "" {
			loc := &DeliveryLocation{}
			if inv.Delivery.LocationID != "" {
				loc.ID = &IDWithScheme{Value: inv.Delivery.LocationID, SchemeID: inv.Delivery.LocationSchemeID}
			}
			if inv.Delivery.Address != nil {
				a := addressToUBL(*inv.Delivery.Address)
				loc.Address = &a
			}
			d.DeliveryLocation = loc
		}
		doc.Delivery = d
	}

	if inv.PaymentInstructions != nil {
		pi := inv.PaymentInstructions
		pm := PaymentMeans{
			PaymentMeansCode: string(pi.TypeCode),
			InstructionNote:  pi.Text,
			PaymentID:        pi.RemittanceInformation,
		}
		for _, ct := range pi.CreditTransfers {
			fa := &FinancialAccount{
				ID:   ct.AccountID,
				Name: ct.AccountName,
			}
			if ct.ServiceProviderID != "" {
				fa.FinancialInstitutionBranch = &FinancialInstitutionBranch{ID: ct.ServiceProviderID}
			}
			pm.PayeeFinancialAccount = fa
		}
		if pi.PaymentCard != nil {
			pm.CardAccount = &CardAccount{
				PrimaryAccountNumberID: pi.PaymentCard.PAN,
				HolderName:             pi.PaymentCard.HolderName,
				NetworkID:              "NA",
			}
		}
		if pi.DirectDebit != nil {
			mandate := &PaymentMandate{ID: pi.DirectDebit.MandateReference}
			if pi.DirectDebit.DebitAccountID != "" {
				mandate.PayerFinancialAccount = &FinancialAccount{ID: pi.DirectDebit.DebitAccountID}
			}
			pm.PaymentMandate = mandate
		}
		doc.PaymentMeans = []PaymentMeans{pm}
	}

	if inv.PaymentTerms != "" {
		doc.PaymentTerms = &PaymentTerms{Note: inv.PaymentTerms}
	}

	for _, a := range inv.Allowances {
		doc.AllowanceCharge = append(doc.AllowanceCharge, allowanceChargeToUBL(a, currency))
	}
	for _, c := range inv.Charges {
		doc.AllowanceCharge = append(doc.AllowanceCharge, allowanceChargeToUBL(c, currency))
	}

	taxTotal := TaxTotal{
		TaxAmount: Amount{Value: centsToString(inv.Totals.TaxAmount), CurrencyID: currency},
	}
	for _, tb := range inv.TaxBreakdown {
		ts := TaxSubtotal{
			TaxableAmount: Amount{Value: centsToString(tb.TaxableAmount), CurrencyID: currency},
			TaxAmount:     Amount{Value: centsToString(tb.TaxAmount), CurrencyID: currency},
			TaxCategory: TaxCategory{
				ID:                     string(tb.CategoryCode),
				Percent:                rateBasisPointsToString(tb.Rate),
				TaxExemptionReason:     tb.ExemptionReason,
				TaxExemptionReasonCode: tb.ExemptionReasonCode,
				TaxScheme:              TaxScheme{ID: "VAT"},
			},
		}
		taxTotal.TaxSubtotal = append(taxTotal.TaxSubtotal, ts)
	}
	doc.TaxTotal = []TaxTotal{taxTotal}

	if inv.TaxCurrencyCode != "" && inv.Totals.TaxAmountCurrency != 0 {
		doc.TaxTotal = append(doc.TaxTotal, TaxTotal{
			TaxAmount: Amount{Value: centsToString(inv.Totals.TaxAmountCurrency), CurrencyID: string(inv.TaxCurrencyCode)},
		})
	}

	doc.LegalMonetaryTotal = MonetaryTotal{
		LineExtensionAmount: Amount{Value: centsToString(inv.Totals.LineTotalAmount), CurrencyID: currency},
		TaxExclusiveAmount:  Amount{Value: centsToString(inv.Totals.TaxExclusiveAmount), CurrencyID: currency},
		TaxInclusiveAmount:  Amount{Value: centsToString(inv.Totals.TaxInclusiveAmount), CurrencyID: currency},
		PayableAmount:       Amount{Value: centsToString(inv.Totals.DueAmount), CurrencyID: currency},
	}
	if inv.Totals.AllowanceTotalAmount != 0 {
		a := Amount{Value: centsToString(inv.Totals.AllowanceTotalAmount), CurrencyID: currency}
		doc.LegalMonetaryTotal.AllowanceTotalAmount = &a
	}
	if inv.Totals.ChargeTotalAmount != 0 {
		a := Amount{Value: centsToString(inv.Totals.ChargeTotalAmount), CurrencyID: currency}
		doc.LegalMonetaryTotal.ChargeTotalAmount = &a
	}
	if inv.Totals.PrepaidAmount != 0 {
		a := Amount{Value: centsToString(inv.Totals.PrepaidAmount), CurrencyID: currency}
		doc.LegalMonetaryTotal.PrepaidAmount = &a
	}
	if inv.Totals.RoundingAmount != 0 {
		a := Amount{Value: centsToString(inv.Totals.RoundingAmount), CurrencyID: currency}
		doc.LegalMonetaryTotal.PayableRoundingAmount = &a
	}

	for _, l := range inv.Lines {
		doc.InvoiceLine = append(doc.InvoiceLine, lineToUBL(l, currency))
	}

	return doc, nil
}

func partyToUBL(p en16931.Party) Party {
	up := Party{
		PostalAddress: addressToUBL(p.Address),
	}

	up.PartyLegalEntity = &PartyLegalEntity{
		RegistrationName: p.Name,
		CompanyLegalForm: p.AdditionalLegalInfo,
	}
	if p.LegalRegistrationID != "" {
		up.PartyLegalEntity.CompanyID = &IDWithScheme{
			Value:    p.LegalRegistrationID,
			SchemeID: p.LegalRegistrationSchemeID,
		}
	}

	if p.TradingName != "" {
		up.PartyName = &PartyName{Name: p.TradingName}
	}

	for _, id := range p.Identifiers {
		up.PartyIdentification = append(up.PartyIdentification, PartyIdentification{
			ID: IDWithScheme{Value: id.ID, SchemeID: id.SchemeID},
		})
	}

	if p.VATIdentifier != "" {
		up.PartyTaxScheme = append(up.PartyTaxScheme, PartyTaxScheme{
			CompanyID: p.VATIdentifier,
			TaxScheme: TaxScheme{ID: "VAT"},
		})
	}
	if p.TaxRegistrationID != "" {
		up.PartyTaxScheme = append(up.PartyTaxScheme, PartyTaxScheme{
			CompanyID: p.TaxRegistrationID,
			TaxScheme: TaxScheme{ID: "TAX"},
		})
	}

	if p.ElectronicAddress != nil {
		up.EndpointID = &IDWithScheme{
			Value:    p.ElectronicAddress.Address,
			SchemeID: p.ElectronicAddress.SchemeID,
		}
	}

	if p.Contact != nil {
		up.Contact = &Contact{
			Name:           p.Contact.Name,
			Telephone:      p.Contact.Telephone,
			ElectronicMail: p.Contact.Email,
		}
	}

	return up
}

func addressToUBL(a en16931.PostalAddress) Address {
	addr := Address{
		StreetName:           a.Line1,
		AdditionalStreetName: a.Line2,
		CityName:             a.City,
		PostalZone:           a.PostCode,
		CountrySubentity:     a.CountrySubdivision,
		Country:              Country{IdentificationCode: string(a.CountryCode)},
	}
	if a.Line3 != "" {
		addr.AddressLine = []AddressLine{{Line: a.Line3}}
	}
	return addr
}

func lineToUBL(l en16931.InvoiceLine, currency string) InvoiceLine {
	ul := InvoiceLine{
		ID:                  l.ID,
		Note:                l.Note,
		InvoicedQuantity:    Quantity{Value: string(l.Quantity), UnitCode: string(l.UnitCode)},
		LineExtensionAmount: Amount{Value: centsToString(l.NetAmount), CurrencyID: currency},
		AccountingCost:      l.AccountingCost,
		Item: Item{
			Name:        l.Item.Name,
			Description: l.Item.Description,
			ClassifiedTaxCategory: TaxCategory{
				ID:        string(l.Tax.CategoryCode),
				Percent:   rateBasisPointsToString(l.Tax.Rate),
				TaxScheme: TaxScheme{ID: "VAT"},
			},
		},
		Price: Price{
			PriceAmount: Amount{Value: centsToString(l.Price.NetPrice), CurrencyID: currency},
		},
	}

	if l.Item.SellerID != "" {
		ul.Item.SellersItemIdentification = &ItemIdentification{ID: l.Item.SellerID}
	}
	if l.Item.BuyerID != "" {
		ul.Item.BuyersItemIdentification = &ItemIdentification{ID: l.Item.BuyerID}
	}
	if l.Item.StandardID != "" {
		ul.Item.StandardItemIdentification = &IDWithSchemeContainer{
			ID: IDWithScheme{Value: l.Item.StandardID, SchemeID: l.Item.StandardSchemeID},
		}
	}
	if l.Item.CountryOfOrigin != "" {
		ul.Item.OriginCountry = &Country{IdentificationCode: string(l.Item.CountryOfOrigin)}
	}
	for _, attr := range l.Item.Attributes {
		ul.Item.AdditionalItemProperty = append(ul.Item.AdditionalItemProperty,
			AdditionalItemProperty{Name: attr.Name, Value: attr.Value})
	}
	for _, cls := range l.Item.ClassificationIDs {
		ul.Item.CommodityClassification = append(ul.Item.CommodityClassification,
			CommodityClassification{ItemClassificationCode: IDWithScheme{Value: cls.ID, SchemeID: cls.SchemeID}})
	}

	if l.Price.BaseQuantity != "" {
		ul.Price.BaseQuantity = &Quantity{Value: string(l.Price.BaseQuantity), UnitCode: string(l.Price.BaseQuantityUnitCode)}
	}
	if l.Price.Discount != 0 {
		ul.Price.AllowanceCharge = &AllowanceCharge{
			ChargeIndicator: "false",
			Amount:          Amount{Value: centsToString(l.Price.Discount), CurrencyID: currency},
		}
	}

	if l.OrderLineReference != "" {
		ul.OrderLineReference = &OrderLineReference{LineID: l.OrderLineReference}
	}

	if l.Period != nil {
		ul.InvoicePeriod = periodToUBL(l.Period)
	}

	for _, a := range l.Allowances {
		ul.AllowanceCharge = append(ul.AllowanceCharge, lineAllowanceChargeToUBL(a, currency))
	}
	for _, c := range l.Charges {
		ul.AllowanceCharge = append(ul.AllowanceCharge, lineAllowanceChargeToUBL(c, currency))
	}

	return ul
}

func allowanceChargeToUBL(dac en16931.DocumentAllowanceCharge, currency string) AllowanceCharge {
	indicator := "false"
	if dac.IsCharge {
		indicator = "true"
	}
	ac := AllowanceCharge{
		ChargeIndicator:           indicator,
		AllowanceChargeReason:     dac.Reason,
		AllowanceChargeReasonCode: dac.ReasonCode,
		Amount:                    Amount{Value: centsToString(dac.Amount), CurrencyID: currency},
		TaxCategory: TaxCategory{
			ID:        string(dac.TaxCategoryCode),
			Percent:   rateBasisPointsToString(dac.TaxRate),
			TaxScheme: TaxScheme{ID: "VAT"},
		},
	}
	if dac.BaseAmount != nil {
		a := Amount{Value: centsToString(*dac.BaseAmount), CurrencyID: currency}
		ac.BaseAmount = &a
	}
	if dac.Percentage != nil {
		ac.MultiplierFactorNumeric = rateBasisPointsToString(*dac.Percentage)
	}
	return ac
}

func lineAllowanceChargeToUBL(lac en16931.LineAllowanceCharge, currency string) AllowanceCharge {
	indicator := "false"
	if lac.IsCharge {
		indicator = "true"
	}
	ac := AllowanceCharge{
		ChargeIndicator:           indicator,
		AllowanceChargeReason:     lac.Reason,
		AllowanceChargeReasonCode: lac.ReasonCode,
		Amount:                    Amount{Value: centsToString(lac.Amount), CurrencyID: currency},
	}
	if lac.BaseAmount != nil {
		a := Amount{Value: centsToString(*lac.BaseAmount), CurrencyID: currency}
		ac.BaseAmount = &a
	}
	if lac.Percentage != nil {
		ac.MultiplierFactorNumeric = rateBasisPointsToString(*lac.Percentage)
	}
	return ac
}

func periodToUBL(p *en16931.InvoicingPeriod) *Period {
	if p == nil {
		return nil
	}
	up := &Period{}
	if p.StartDate != nil {
		up.StartDate = p.StartDate.Format("2006-01-02")
	}
	if p.EndDate != nil {
		up.EndDate = p.EndDate.Format("2006-01-02")
	}
	return up
}

func centsToString(cents int64) string {
	whole := cents / 100
	frac := cents % 100
	if frac < 0 {
		frac = -frac
	}
	return strconv.FormatInt(whole, 10) + "." + fmt.Sprintf("%02d", frac)
}

func rateBasisPointsToString(bp int) string {
	whole := bp / 100
	frac := bp % 100
	if frac == 0 {
		return strconv.Itoa(whole)
	}
	return strconv.Itoa(whole) + "." + fmt.Sprintf("%02d", frac)
}
