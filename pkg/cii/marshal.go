package cii

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"

	"github.com/tahayassine/facturx-go/pkg/en16931"
)

// Encode converts an EN 16931 Invoice to CII XML bytes.
func Encode(inv *en16931.Invoice) ([]byte, error) {
	doc, err := toCII(inv)
	if err != nil {
		return nil, err
	}
	output, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("cii: marshal XML: %w", err)
	}

	// Go's encoding/xml uses default namespaces instead of prefixes.
	// CII requires rsm:/ram:/udt:/qdt: prefixes. We fix that here.
	result := string(output)
	result = fixCIINamespaces(result)

	return append([]byte(xml.Header), []byte(result)...), nil
}

// fixCIINamespaces converts Go's default-namespace XML output to prefixed CII format.
//
// Go's encoding/xml outputs the root element as `<CrossIndustryInvoice xmlns:rsm="..." ...>`
// because the namespaces come from the NSrsm/NSram/... struct fields. The
// element itself is unprefixed. CII (and downstream Factur-X parsers) require
// the rsm: prefix, so we add it post-hoc.
func fixCIINamespaces(s string) string {
	// Add rsm: prefix to the root element. The xmlns:* declarations stay where
	// Go put them — the encoder already wrote them on the root.
	s = strings.Replace(s, "<CrossIndustryInvoice ", "<rsm:CrossIndustryInvoice ", 1)
	s = strings.Replace(s, "<CrossIndustryInvoice>", "<rsm:CrossIndustryInvoice>", 1)
	s = strings.Replace(s, "</CrossIndustryInvoice>", "</rsm:CrossIndustryInvoice>", 1)

	// In rare cases (legacy struct shapes) Go may have emitted default-namespace
	// attributes on child elements. Strip them so they don't shadow the prefixed
	// declarations on the root.
	s = strings.ReplaceAll(s, " xmlns=\""+NSrsm+"\"", "")
	s = strings.ReplaceAll(s, " xmlns=\""+NSram+"\"", "")
	s = strings.ReplaceAll(s, " xmlns=\""+NSudt+"\"", "")
	s = strings.ReplaceAll(s, " xmlns=\""+NSqudt+"\"", "")

	// Prefix rsm: elements (direct children of root)
	for _, elem := range []string{"ExchangedDocumentContext", "ExchangedDocument", "SupplyChainTradeTransaction"} {
		s = strings.ReplaceAll(s, "<"+elem, "<rsm:"+elem)
		s = strings.ReplaceAll(s, "</"+elem, "</rsm:"+elem)
	}

	// Prefix ram: elements (all business data elements)
	ramElements := []string{
		"BusinessProcessSpecifiedDocumentContextParameter", "GuidelineSpecifiedDocumentContextParameter",
		"ID", "TypeCode", "IssueDateTime", "IncludedNote", "Content", "SubjectCode",
		"IncludedSupplyChainTradeLineItem", "ApplicableHeaderTradeAgreement",
		"ApplicableHeaderTradeDelivery", "ApplicableHeaderTradeSettlement",
		"BuyerReference", "SellerTradeParty", "BuyerTradeParty",
		"SellerTaxRepresentativeTradeParty", "BuyerOrderReferencedDocument",
		"SellerOrderReferencedDocument", "ContractReferencedDocument",
		"AdditionalReferencedDocument", "SpecifiedProcuringProject",
		"Name", "Description", "GlobalID", "SpecifiedLegalOrganization",
		"TradingBusinessName", "DefinedTradeContact", "PersonName",
		"TelephoneUniversalCommunication", "EmailURIUniversalCommunication",
		"CompleteNumber", "URIID", "PostalTradeAddress", "URIUniversalCommunication",
		"SpecifiedTaxRegistration", "PostcodeCode", "LineOne", "LineTwo", "LineThree",
		"CityName", "CountryID", "CountrySubDivisionName",
		"ShipToTradeParty", "ActualDeliverySupplyChainEvent", "OccurrenceDateTime",
		"DespatchAdviceReferencedDocument", "ReceivingAdviceReferencedDocument",
		"CreditorReferenceID", "PaymentReference", "TaxCurrencyCode", "InvoiceCurrencyCode",
		"PayeeTradeParty", "SpecifiedTradeSettlementPaymentMeans",
		"ApplicableTradeTax", "BillingSpecifiedPeriod",
		"SpecifiedTradeAllowanceCharge", "SpecifiedTradePaymentTerms",
		"SpecifiedTradeSettlementHeaderMonetarySummation",
		"InvoiceReferencedDocument", "ReceivableSpecifiedTradeAccountingAccount",
		"Information", "ApplicableTradeSettlementFinancialCard",
		"PayerPartyDebtorFinancialAccount", "PayeePartyCreditorFinancialAccount",
		"PayeeSpecifiedCreditorFinancialInstitution",
		"IBANID", "AccountName", "ProprietaryID", "BICID", "CardholderName",
		"CalculatedAmount", "ExemptionReason", "BasisAmount", "CategoryCode",
		"ExemptionReasonCode", "TaxPointDate", "DueDateTypeCode", "RateApplicablePercent",
		"StartDateTime", "EndDateTime",
		"ChargeIndicator", "CalculationPercent", "ActualAmount", "ReasonCode", "Reason",
		"CategoryTradeTax", "DirectDebitMandateID", "DueDateDateTime",
		"LineTotalAmount", "ChargeTotalAmount", "AllowanceTotalAmount",
		"TaxBasisTotalAmount", "TaxTotalAmount", "RoundingAmount",
		"GrandTotalAmount", "TotalPrepaidAmount", "DuePayableAmount",
		"IssuerAssignedID", "FormattedIssueDateTime",
		"AssociatedDocumentLineDocument", "LineID",
		"SpecifiedTradeProduct", "SellerAssignedID", "BuyerAssignedID",
		"ApplicableProductCharacteristic", "DesignatedProductClassification",
		"OriginTradeCountry", "ClassCode", "Value",
		"SpecifiedLineTradeAgreement", "GrossPriceProductTradePrice",
		"NetPriceProductTradePrice", "ChargeAmount", "BasisQuantity",
		"AppliedTradeAllowanceCharge",
		"SpecifiedLineTradeDelivery", "BilledQuantity",
		"SpecifiedLineTradeSettlement",
		"SpecifiedTradeSettlementLineMonetarySummation",
		"AttachmentBinaryObject", "URIID",
	}

	for _, elem := range ramElements {
		s = strings.ReplaceAll(s, "<"+elem, "<ram:"+elem)
		s = strings.ReplaceAll(s, "</"+elem, "</ram:"+elem)
	}

	// Prefix udt: elements
	for _, elem := range []string{"DateTimeString", "Indicator"} {
		s = strings.ReplaceAll(s, "<"+elem, "<udt:"+elem)
		s = strings.ReplaceAll(s, "</"+elem, "</udt:"+elem)
	}

	// Remove duplicate xmlns:rsm/ram/udt/qdt attributes that Go may have added
	s = removeDuplicateNS(s)

	return s
}

func removeDuplicateNS(s string) string {
	// Remove xmlns:X="" empty attributes that Go adds when we set them in struct
	s = strings.ReplaceAll(s, ` xmlns:rsm=""`, "")
	s = strings.ReplaceAll(s, ` xmlns:ram=""`, "")
	s = strings.ReplaceAll(s, ` xmlns:qdt=""`, "")
	s = strings.ReplaceAll(s, ` xmlns:udt=""`, "")
	return s
}

func toCII(inv *en16931.Invoice) (*CrossIndustryInvoice, error) {
	doc := &CrossIndustryInvoice{
		NSrsm:  NSrsm,
		NSram:  NSram,
		NSqudt: NSqudt,
		NSudt:  NSudt,
	}

	doc.ExchangedDocumentContext = ExchangedDocumentContext{
		GuidelineSpecifiedDocumentContextParameter: DocumentContextParameter{
			ID: inv.ProcessControl.SpecificationIdentifier,
		},
	}
	if inv.ProcessControl.BusinessProcessType != "" {
		doc.ExchangedDocumentContext.BusinessProcessSpecifiedDocumentContextParameter = &DocumentContextParameter{
			ID: inv.ProcessControl.BusinessProcessType,
		}
	}

	doc.ExchangedDocument = ExchangedDocument{
		ID:            inv.Number,
		TypeCode:      string(inv.TypeCode),
		IssueDateTime: dateTimeToCII(inv.IssueDate),
	}
	for _, n := range inv.Notes {
		doc.ExchangedDocument.Notes = append(doc.ExchangedDocument.Notes, Note{
			Content:     n.Text,
			SubjectCode: n.SubjectCode,
		})
	}

	agreement := HeaderTradeAgreement{
		BuyerReference:   inv.BuyerReference,
		SellerTradeParty: partyToCII(inv.Seller),
		BuyerTradeParty:  partyToCII(inv.Buyer),
	}

	if inv.SellerTaxRepresentative != nil {
		tp := &TradeParty{
			Name:               inv.SellerTaxRepresentative.Name,
			PostalTradeAddress: addressToCII(inv.SellerTaxRepresentative.Address),
			SpecifiedTaxRegistration: []TaxRegistration{
				{ID: IDType{Value: inv.SellerTaxRepresentative.VATIdentifier, SchemeID: "VA"}},
			},
		}
		agreement.SellerTaxRepresentativeTradeParty = tp
	}

	if inv.OrderReference != "" {
		agreement.BuyerOrderReferencedDocument = &ReferencedDocument{IssuerAssignedID: inv.OrderReference}
	}
	if inv.SalesOrderReference != "" {
		agreement.SellerOrderReferencedDocument = &ReferencedDocument{IssuerAssignedID: inv.SalesOrderReference}
	}
	if inv.ContractReference != "" {
		agreement.ContractReferencedDocument = &ReferencedDocument{IssuerAssignedID: inv.ContractReference}
	}
	if inv.ProjectReference != "" {
		agreement.SpecifiedProcuringProject = &ProcuringProject{ID: inv.ProjectReference}
	}

	for _, ad := range inv.AdditionalDocuments {
		ref := AdditionalReferencedDocument{
			IssuerAssignedID: ad.ID,
			Name:             ad.Description,
			URIID:            ad.Location,
		}
		if len(ad.Content) > 0 {
			ref.AttachmentBinaryObject = &BinaryObject{
				Value:    ad.Content,
				MimeCode: ad.MIMECode,
				Filename: ad.Filename,
			}
		}
		agreement.AdditionalReferencedDocuments = append(agreement.AdditionalReferencedDocuments, ref)
	}

	delivery := HeaderTradeDelivery{}
	if inv.Delivery != nil {
		if inv.Delivery.Name != "" || inv.Delivery.Address != nil {
			tp := &TradeParty{Name: inv.Delivery.Name}
			if inv.Delivery.Address != nil {
				tp.PostalTradeAddress = addressToCII(*inv.Delivery.Address)
			}
			delivery.ShipToTradeParty = tp
		}
		if inv.Delivery.Date != nil {
			delivery.ActualDeliverySupplyChainEvent = &SupplyChainEvent{
				OccurrenceDateTime: dateTimeToCII(*inv.Delivery.Date),
			}
		}
	}
	if inv.DespatchAdviceReference != "" {
		delivery.DespatchAdviceReferencedDocument = &ReferencedDocument{IssuerAssignedID: inv.DespatchAdviceReference}
	}
	if inv.ReceivingAdviceReference != "" {
		delivery.ReceivingAdviceReferencedDocument = &ReferencedDocument{IssuerAssignedID: inv.ReceivingAdviceReference}
	}

	settlement := HeaderTradeSettlement{
		InvoiceCurrencyCode: string(inv.CurrencyCode),
		TaxCurrencyCode:     string(inv.TaxCurrencyCode),
	}

	if inv.Payee != nil {
		tp := &TradeParty{Name: inv.Payee.Name}
		if inv.Payee.Identifier != nil {
			tp.ID = []IDType{{Value: inv.Payee.Identifier.ID, SchemeID: inv.Payee.Identifier.SchemeID}}
		}
		if inv.Payee.LegalRegistrationID != "" {
			tp.SpecifiedLegalOrganization = &LegalOrganization{
				ID: &IDType{Value: inv.Payee.LegalRegistrationID, SchemeID: inv.Payee.LegalRegistrationSchemeID},
			}
		}
		settlement.PayeeTradeParty = tp
	}

	if inv.PaymentInstructions != nil {
		pi := inv.PaymentInstructions
		settlement.PaymentReference = pi.RemittanceInformation

		pm := PaymentMeans{
			TypeCode:    string(pi.TypeCode),
			Information: pi.Text,
		}

		for _, ct := range pi.CreditTransfers {
			pm.PayeePartyCreditorFinancialAccount = &FinancialAccount{
				IBANID:      ct.AccountID,
				AccountName: ct.AccountName,
			}
			if ct.ServiceProviderID != "" {
				pm.PayeeSpecifiedCreditorFinancialInstitution = &FinancialInstitution{BICID: ct.ServiceProviderID}
			}
		}

		if pi.PaymentCard != nil {
			pm.ApplicableTradeSettlementFinancialCard = &FinancialCard{
				ID:             pi.PaymentCard.PAN,
				CardholderName: pi.PaymentCard.HolderName,
			}
		}

		if pi.DirectDebit != nil {
			if pi.DirectDebit.DebitAccountID != "" {
				pm.PayerPartyDebtorFinancialAccount = &FinancialAccount{IBANID: pi.DirectDebit.DebitAccountID}
			}
			settlement.CreditorReferenceID = pi.DirectDebit.CreditorID
		}

		settlement.SpecifiedTradeSettlementPaymentMeans = []PaymentMeans{pm}
	}

	for _, tb := range inv.TaxBreakdown {
		tt := TradeTax{
			CalculatedAmount:      amountToCII(tb.TaxAmount),
			TypeCode:              "VAT",
			BasisAmount:           amountToCII(tb.TaxableAmount),
			CategoryCode:          string(tb.CategoryCode),
			RateApplicablePercent: rateBasisPointsToString(tb.Rate),
			ExemptionReason:       tb.ExemptionReason,
			ExemptionReasonCode:   tb.ExemptionReasonCode,
		}
		settlement.ApplicableTradeTax = append(settlement.ApplicableTradeTax, tt)
	}

	for _, a := range inv.Allowances {
		settlement.SpecifiedTradeAllowanceCharge = append(settlement.SpecifiedTradeAllowanceCharge, allowanceChargeToCII(a))
	}
	for _, c := range inv.Charges {
		settlement.SpecifiedTradeAllowanceCharge = append(settlement.SpecifiedTradeAllowanceCharge, allowanceChargeToCII(c))
	}

	if inv.PaymentTerms != "" || inv.DueDate != nil {
		pt := &PaymentTerms{Description: inv.PaymentTerms}
		if inv.DueDate != nil {
			dt := dateTimeToCII(*inv.DueDate)
			pt.DueDateDateTime = &dt
		}
		if inv.PaymentInstructions != nil && inv.PaymentInstructions.DirectDebit != nil {
			pt.DirectDebitMandateID = inv.PaymentInstructions.DirectDebit.MandateReference
		}
		settlement.SpecifiedTradePaymentTerms = pt
	}

	ms := MonetarySummation{
		LineTotalAmount:     amountToCII(inv.Totals.LineTotalAmount),
		TaxBasisTotalAmount: amountToCII(inv.Totals.TaxExclusiveAmount),
		GrandTotalAmount:    amountToCII(inv.Totals.TaxInclusiveAmount),
		DuePayableAmount:    amountToCII(inv.Totals.DueAmount),
	}
	if inv.Totals.AllowanceTotalAmount != 0 {
		a := amountToCII(inv.Totals.AllowanceTotalAmount)
		ms.AllowanceTotalAmount = &a
	}
	if inv.Totals.ChargeTotalAmount != 0 {
		a := amountToCII(inv.Totals.ChargeTotalAmount)
		ms.ChargeTotalAmount = &a
	}
	if inv.Totals.PrepaidAmount != 0 {
		a := amountToCII(inv.Totals.PrepaidAmount)
		ms.TotalPrepaidAmount = &a
	}
	if inv.Totals.RoundingAmount != 0 {
		a := amountToCII(inv.Totals.RoundingAmount)
		ms.RoundingAmount = &a
	}

	ms.TaxTotalAmount = append(ms.TaxTotalAmount, TaxTotalAmount{
		Amount:     centsToString(inv.Totals.TaxAmount),
		CurrencyID: string(inv.CurrencyCode),
	})
	if inv.TaxCurrencyCode != "" && inv.Totals.TaxAmountCurrency != 0 {
		ms.TaxTotalAmount = append(ms.TaxTotalAmount, TaxTotalAmount{
			Amount:     centsToString(inv.Totals.TaxAmountCurrency),
			CurrencyID: string(inv.TaxCurrencyCode),
		})
	}

	settlement.SpecifiedTradeSettlementHeaderMonetarySummation = ms

	for _, ref := range inv.PrecedingInvoices {
		ird := &InvoiceReferencedDocument{
			IssuerAssignedID: ref.Number,
		}
		if ref.IssueDate != nil {
			dt := dateTimeToCII(*ref.IssueDate)
			ird.FormattedIssueDateTime = &dt
		}
		settlement.InvoiceReferencedDocument = ird
	}

	if inv.AccountingCost != "" {
		settlement.ReceivableSpecifiedTradeAccountingAccount = &AccountingAccount{ID: inv.AccountingCost}
	}

	var lines []SupplyChainTradeLineItem
	for _, l := range inv.Lines {
		lines = append(lines, lineToCII(l))
	}

	doc.SupplyChainTradeTransaction = SupplyChainTradeTransaction{
		Lines:                           lines,
		ApplicableHeaderTradeAgreement:  agreement,
		ApplicableHeaderTradeDelivery:   delivery,
		ApplicableHeaderTradeSettlement: settlement,
	}

	return doc, nil
}

func partyToCII(p en16931.Party) TradeParty {
	tp := TradeParty{
		Name:               p.Name,
		PostalTradeAddress: addressToCII(p.Address),
	}

	for _, id := range p.Identifiers {
		if id.SchemeID != "" {
			tp.GlobalID = append(tp.GlobalID, IDType{Value: id.ID, SchemeID: id.SchemeID})
		} else {
			tp.ID = append(tp.ID, IDType{Value: id.ID})
		}
	}

	if p.LegalRegistrationID != "" || p.TradingName != "" {
		lo := &LegalOrganization{TradingName: p.TradingName}
		if p.LegalRegistrationID != "" {
			lo.ID = &IDType{Value: p.LegalRegistrationID, SchemeID: p.LegalRegistrationSchemeID}
		}
		tp.SpecifiedLegalOrganization = lo
	}

	if p.VATIdentifier != "" {
		tp.SpecifiedTaxRegistration = append(tp.SpecifiedTaxRegistration, TaxRegistration{
			ID: IDType{Value: p.VATIdentifier, SchemeID: "VA"},
		})
	}
	if p.TaxRegistrationID != "" {
		tp.SpecifiedTaxRegistration = append(tp.SpecifiedTaxRegistration, TaxRegistration{
			ID: IDType{Value: p.TaxRegistrationID, SchemeID: "FC"},
		})
	}

	if p.ElectronicAddress != nil {
		tp.URIUniversalCommunication = &UniversalCommunication{
			URIID: &IDType{Value: p.ElectronicAddress.Address, SchemeID: p.ElectronicAddress.SchemeID},
		}
	}

	if p.Contact != nil {
		tc := &TradeContact{PersonName: p.Contact.Name}
		if p.Contact.Telephone != "" {
			tc.Telephone = &UniversalCommunication{Complete: p.Contact.Telephone}
		}
		if p.Contact.Email != "" {
			tc.Email = &UniversalCommunication{URIID: &IDType{Value: p.Contact.Email}}
		}
		tp.DefinedTradeContact = tc
	}

	return tp
}

func addressToCII(a en16931.PostalAddress) TradeAddress {
	return TradeAddress{
		PostcodeCode:           a.PostCode,
		LineOne:                a.Line1,
		LineTwo:                a.Line2,
		LineThree:              a.Line3,
		CityName:               a.City,
		CountryID:              string(a.CountryCode),
		CountrySubDivisionName: a.CountrySubdivision,
	}
}

func lineToCII(l en16931.InvoiceLine) SupplyChainTradeLineItem {
	item := SupplyChainTradeLineItem{
		AssociatedDocumentLineDocument: LineDocument{LineID: l.ID},
		SpecifiedTradeProduct: TradeProduct{
			Name:             l.Item.Name,
			Description:      l.Item.Description,
			SellerAssignedID: l.Item.SellerID,
			BuyerAssignedID:  l.Item.BuyerID,
		},
		SpecifiedLineTradeDelivery: LineTradeDelivery{
			BilledQuantity: Quantity{Value: string(l.Quantity), UnitCode: string(l.UnitCode)},
		},
		SpecifiedLineTradeSettlement: LineTradeSettlement{
			ApplicableTradeTax: LineTradeTax{
				TypeCode:              "VAT",
				CategoryCode:          string(l.Tax.CategoryCode),
				RateApplicablePercent: rateBasisPointsToString(l.Tax.Rate),
			},
			SpecifiedTradeSettlementLineMonetarySummation: LineMonetarySummation{
				LineTotalAmount: amountToCII(l.NetAmount),
			},
		},
	}

	if l.Note != "" {
		item.AssociatedDocumentLineDocument.Notes = []Note{{Content: l.Note}}
	}

	if l.Item.StandardID != "" {
		item.SpecifiedTradeProduct.GlobalID = &IDType{Value: l.Item.StandardID, SchemeID: l.Item.StandardSchemeID}
	}
	if l.Item.CountryOfOrigin != "" {
		item.SpecifiedTradeProduct.OriginTradeCountry = &TradeCountry{ID: string(l.Item.CountryOfOrigin)}
	}
	for _, attr := range l.Item.Attributes {
		item.SpecifiedTradeProduct.ApplicableProductCharacteristic = append(
			item.SpecifiedTradeProduct.ApplicableProductCharacteristic,
			ProductCharacteristic{Description: attr.Name, Value: attr.Value},
		)
	}
	for _, cls := range l.Item.ClassificationIDs {
		item.SpecifiedTradeProduct.DesignatedProductClassification = append(
			item.SpecifiedTradeProduct.DesignatedProductClassification,
			ProductClassification{ClassCode: IDType{Value: cls.ID, SchemeID: cls.SchemeID}},
		)
	}

	netPrice := TradePrice{ChargeAmount: amountToCII(l.Price.NetPrice)}
	if l.Price.BaseQuantity != "" {
		netPrice.BasisQuantity = &Quantity{Value: string(l.Price.BaseQuantity), UnitCode: string(l.Price.BaseQuantityUnitCode)}
	}
	item.SpecifiedLineTradeAgreement = LineTradeAgreement{
		NetPriceProductTradePrice: netPrice,
	}
	if l.Price.GrossPrice != 0 {
		gp := &TradePrice{ChargeAmount: amountToCII(l.Price.GrossPrice)}
		if l.Price.Discount != 0 {
			gp.AppliedTradeAllowanceCharge = &TradeAllowanceCharge{
				ChargeIndicator: Indicator{Indicator: false},
				ActualAmount:    amountToCII(l.Price.Discount),
			}
		}
		item.SpecifiedLineTradeAgreement.GrossPriceProductTradePrice = gp
	}

	if l.OrderLineReference != "" {
		item.SpecifiedLineTradeAgreement.BuyerOrderReferencedDocument = &ReferencedDocument{IssuerAssignedID: l.OrderLineReference}
	}

	for _, a := range l.Allowances {
		item.SpecifiedLineTradeSettlement.SpecifiedTradeAllowanceCharge = append(
			item.SpecifiedLineTradeSettlement.SpecifiedTradeAllowanceCharge,
			lineAllowanceChargeToCII(a),
		)
	}
	for _, c := range l.Charges {
		item.SpecifiedLineTradeSettlement.SpecifiedTradeAllowanceCharge = append(
			item.SpecifiedLineTradeSettlement.SpecifiedTradeAllowanceCharge,
			lineAllowanceChargeToCII(c),
		)
	}

	if l.Period != nil {
		item.SpecifiedLineTradeSettlement.BillingSpecifiedPeriod = periodToCII(l.Period)
	}

	if l.AccountingCost != "" {
		item.SpecifiedLineTradeSettlement.ReceivableSpecifiedTradeAccountingAccount = &AccountingAccount{ID: l.AccountingCost}
	}

	return item
}

func allowanceChargeToCII(dac en16931.DocumentAllowanceCharge) TradeAllowanceCharge {
	ac := TradeAllowanceCharge{
		ChargeIndicator: Indicator{Indicator: dac.IsCharge},
		ActualAmount:    amountToCII(dac.Amount),
		Reason:          dac.Reason,
		ReasonCode:      dac.ReasonCode,
	}
	if dac.BaseAmount != nil {
		a := amountToCII(*dac.BaseAmount)
		ac.BasisAmount = &a
	}
	if dac.Percentage != nil {
		ac.CalculationPercent = rateBasisPointsToString(*dac.Percentage)
	}
	ac.CategoryTradeTax = &TradeTax{
		TypeCode:              "VAT",
		CategoryCode:          string(dac.TaxCategoryCode),
		RateApplicablePercent: rateBasisPointsToString(dac.TaxRate),
	}
	return ac
}

func lineAllowanceChargeToCII(lac en16931.LineAllowanceCharge) TradeAllowanceCharge {
	ac := TradeAllowanceCharge{
		ChargeIndicator: Indicator{Indicator: lac.IsCharge},
		ActualAmount:    amountToCII(lac.Amount),
		Reason:          lac.Reason,
		ReasonCode:      lac.ReasonCode,
	}
	if lac.BaseAmount != nil {
		a := amountToCII(*lac.BaseAmount)
		ac.BasisAmount = &a
	}
	if lac.Percentage != nil {
		ac.CalculationPercent = rateBasisPointsToString(*lac.Percentage)
	}
	return ac
}

func periodToCII(p *en16931.InvoicingPeriod) *Period {
	if p == nil {
		return nil
	}
	cp := &Period{}
	if p.StartDate != nil {
		dt := dateTimeToCII(*p.StartDate)
		cp.StartDateTime = &dt
	}
	if p.EndDate != nil {
		dt := dateTimeToCII(*p.EndDate)
		cp.EndDateTime = &dt
	}
	return cp
}

func dateTimeToCII(t interface{ Format(string) string }) DateTime {
	return DateTime{
		DateTimeString: DateTimeString{
			Value:  t.Format("20060102"),
			Format: "102",
		},
	}
}

func amountToCII(cents int64) Amount {
	return Amount{Value: centsToString(cents)}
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
