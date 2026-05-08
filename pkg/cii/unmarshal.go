package cii

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tahayassine/facturx-go/pkg/en16931"
)

// Decode parses CII XML bytes into an EN 16931 Invoice.
func Decode(data []byte) (*en16931.Invoice, error) {
	// Strip namespace prefixes (rsm:, ram:, udt:, qdt:) for Go's xml decoder,
	// which works better with namespace URIs than prefixes.
	cleaned := stripNSPrefixes(string(data))

	var doc CrossIndustryInvoice
	if err := xml.Unmarshal([]byte(cleaned), &doc); err != nil {
		return nil, fmt.Errorf("cii: unmarshal XML: %w", err)
	}
	return fromCII(&doc)
}

// stripNSPrefixes removes rsm:/ram:/udt:/qdt: prefixes from element names,
// converting them to use default namespace declarations instead.
// This is needed because Go's encoding/xml doesn't handle prefixed namespaces well.
func stripNSPrefixes(s string) string {
	s = strings.ReplaceAll(s, "<rsm:", "<")
	s = strings.ReplaceAll(s, "</rsm:", "</")
	s = strings.ReplaceAll(s, "<ram:", "<")
	s = strings.ReplaceAll(s, "</ram:", "</")
	s = strings.ReplaceAll(s, "<udt:", "<")
	s = strings.ReplaceAll(s, "</udt:", "</")
	s = strings.ReplaceAll(s, "<qdt:", "<")
	s = strings.ReplaceAll(s, "</qdt:", "</")

	// Also remove xmlns:prefix declarations since elements are now unprefixed
	s = strings.ReplaceAll(s, "xmlns:rsm=", "xmlns=")
	s = strings.ReplaceAll(s, "xmlns:ram=\""+NSram+"\"", "")
	s = strings.ReplaceAll(s, "xmlns:udt=\""+NSudt+"\"", "")
	s = strings.ReplaceAll(s, "xmlns:qdt=\""+NSqudt+"\"", "")

	return s
}

func fromCII(doc *CrossIndustryInvoice) (*en16931.Invoice, error) {
	inv := &en16931.Invoice{}

	header := doc.ExchangedDocument
	inv.Number = header.ID
	inv.TypeCode = en16931.InvoiceTypeCode(header.TypeCode)

	issueDate, err := parseCIIDate(header.IssueDateTime)
	if err != nil {
		return nil, fmt.Errorf("cii: parse issue date: %w", err)
	}
	inv.IssueDate = issueDate

	for _, n := range header.Notes {
		inv.Notes = append(inv.Notes, en16931.InvoiceNote{
			Text:        n.Content,
			SubjectCode: n.SubjectCode,
		})
	}

	ctx := doc.ExchangedDocumentContext
	inv.ProcessControl = en16931.ProcessControl{
		SpecificationIdentifier: ctx.GuidelineSpecifiedDocumentContextParameter.ID,
	}
	if ctx.BusinessProcessSpecifiedDocumentContextParameter != nil {
		inv.ProcessControl.BusinessProcessType = ctx.BusinessProcessSpecifiedDocumentContextParameter.ID
	}

	txn := doc.SupplyChainTradeTransaction
	agreement := txn.ApplicableHeaderTradeAgreement
	settlement := txn.ApplicableHeaderTradeSettlement

	inv.BuyerReference = agreement.BuyerReference
	inv.CurrencyCode = en16931.CurrencyCode(settlement.InvoiceCurrencyCode)
	if settlement.TaxCurrencyCode != "" {
		inv.TaxCurrencyCode = en16931.CurrencyCode(settlement.TaxCurrencyCode)
	}

	inv.Seller = partyFromCII(agreement.SellerTradeParty)
	inv.Buyer = partyFromCII(agreement.BuyerTradeParty)

	if agreement.SellerTaxRepresentativeTradeParty != nil {
		p := partyFromCII(*agreement.SellerTaxRepresentativeTradeParty)
		inv.SellerTaxRepresentative = &en16931.TaxRepresentative{
			Name:          p.Name,
			VATIdentifier: p.VATIdentifier,
			Address:       p.Address,
		}
	}

	if settlement.PayeeTradeParty != nil {
		p := partyFromCII(*settlement.PayeeTradeParty)
		inv.Payee = &en16931.PayeeParty{Name: p.Name}
		if len(p.Identifiers) > 0 {
			inv.Payee.Identifier = &p.Identifiers[0]
		}
		inv.Payee.LegalRegistrationID = p.LegalRegistrationID
		inv.Payee.LegalRegistrationSchemeID = p.LegalRegistrationSchemeID
	}

	if agreement.BuyerOrderReferencedDocument != nil {
		inv.OrderReference = agreement.BuyerOrderReferencedDocument.IssuerAssignedID
	}
	if agreement.SellerOrderReferencedDocument != nil {
		inv.SalesOrderReference = agreement.SellerOrderReferencedDocument.IssuerAssignedID
	}
	if agreement.ContractReferencedDocument != nil {
		inv.ContractReference = agreement.ContractReferencedDocument.IssuerAssignedID
	}
	if agreement.SpecifiedProcuringProject != nil {
		inv.ProjectReference = agreement.SpecifiedProcuringProject.ID
	}

	delivery := txn.ApplicableHeaderTradeDelivery
	if delivery.ShipToTradeParty != nil || delivery.ActualDeliverySupplyChainEvent != nil {
		del := &en16931.Delivery{}
		if delivery.ShipToTradeParty != nil {
			p := partyFromCII(*delivery.ShipToTradeParty)
			del.Name = p.Name
			del.Address = &p.Address
		}
		if delivery.ActualDeliverySupplyChainEvent != nil {
			d, err := parseCIIDate(delivery.ActualDeliverySupplyChainEvent.OccurrenceDateTime)
			if err == nil {
				del.Date = &d
			}
		}
		inv.Delivery = del
	}

	if delivery.DespatchAdviceReferencedDocument != nil {
		inv.DespatchAdviceReference = delivery.DespatchAdviceReferencedDocument.IssuerAssignedID
	}
	if delivery.ReceivingAdviceReferencedDocument != nil {
		inv.ReceivingAdviceReference = delivery.ReceivingAdviceReferencedDocument.IssuerAssignedID
	}

	for _, pm := range settlement.SpecifiedTradeSettlementPaymentMeans {
		if inv.PaymentInstructions == nil {
			inv.PaymentInstructions = &en16931.PaymentInstructions{}
		}
		inv.PaymentInstructions.TypeCode = en16931.PaymentMeansCode(pm.TypeCode)
		inv.PaymentInstructions.Text = pm.Information

		if pm.PayeePartyCreditorFinancialAccount != nil {
			ct := en16931.CreditTransfer{
				AccountID:   pm.PayeePartyCreditorFinancialAccount.IBANID,
				AccountName: pm.PayeePartyCreditorFinancialAccount.AccountName,
			}
			if pm.PayeeSpecifiedCreditorFinancialInstitution != nil {
				ct.ServiceProviderID = pm.PayeeSpecifiedCreditorFinancialInstitution.BICID
			}
			inv.PaymentInstructions.CreditTransfers = append(inv.PaymentInstructions.CreditTransfers, ct)
		}
		if pm.ApplicableTradeSettlementFinancialCard != nil {
			inv.PaymentInstructions.PaymentCard = &en16931.PaymentCard{
				PAN:        pm.ApplicableTradeSettlementFinancialCard.ID,
				HolderName: pm.ApplicableTradeSettlementFinancialCard.CardholderName,
			}
		}
		if pm.PayerPartyDebtorFinancialAccount != nil {
			if inv.PaymentInstructions.DirectDebit == nil {
				inv.PaymentInstructions.DirectDebit = &en16931.DirectDebit{}
			}
			inv.PaymentInstructions.DirectDebit.DebitAccountID = pm.PayerPartyDebtorFinancialAccount.IBANID
		}
	}

	if settlement.SpecifiedTradePaymentTerms != nil {
		inv.PaymentTerms = settlement.SpecifiedTradePaymentTerms.Description
		if settlement.SpecifiedTradePaymentTerms.DueDateDateTime != nil {
			d, err := parseCIIDate(*settlement.SpecifiedTradePaymentTerms.DueDateDateTime)
			if err == nil {
				inv.DueDate = &d
			}
		}
		if settlement.SpecifiedTradePaymentTerms.DirectDebitMandateID != "" {
			if inv.PaymentInstructions == nil {
				inv.PaymentInstructions = &en16931.PaymentInstructions{}
			}
			if inv.PaymentInstructions.DirectDebit == nil {
				inv.PaymentInstructions.DirectDebit = &en16931.DirectDebit{}
			}
			inv.PaymentInstructions.DirectDebit.MandateReference = settlement.SpecifiedTradePaymentTerms.DirectDebitMandateID
		}
	}

	if settlement.CreditorReferenceID != "" && inv.PaymentInstructions != nil && inv.PaymentInstructions.DirectDebit != nil {
		inv.PaymentInstructions.DirectDebit.CreditorID = settlement.CreditorReferenceID
	}
	if settlement.PaymentReference != "" && inv.PaymentInstructions != nil {
		inv.PaymentInstructions.RemittanceInformation = settlement.PaymentReference
	}

	for _, ac := range settlement.SpecifiedTradeAllowanceCharge {
		dac := documentAllowanceChargeFromCII(ac)
		if dac.IsCharge {
			inv.Charges = append(inv.Charges, dac)
		} else {
			inv.Allowances = append(inv.Allowances, dac)
		}
	}

	for _, tax := range settlement.ApplicableTradeTax {
		tb := en16931.TaxBreakdown{
			TaxableAmount:       parseAmountCents(tax.BasisAmount.Value),
			TaxAmount:           parseAmountCents(tax.CalculatedAmount.Value),
			CategoryCode:        en16931.TaxCategoryCode(tax.CategoryCode),
			Rate:                parseRateBasisPoints(tax.RateApplicablePercent),
			ExemptionReason:     tax.ExemptionReason,
			ExemptionReasonCode: tax.ExemptionReasonCode,
		}
		inv.TaxBreakdown = append(inv.TaxBreakdown, tb)
	}

	ms := settlement.SpecifiedTradeSettlementHeaderMonetarySummation
	inv.Totals = en16931.DocumentTotals{
		LineTotalAmount:    parseAmountCents(ms.LineTotalAmount.Value),
		TaxExclusiveAmount: parseAmountCents(ms.TaxBasisTotalAmount.Value),
		TaxInclusiveAmount: parseAmountCents(ms.GrandTotalAmount.Value),
		DueAmount:          parseAmountCents(ms.DuePayableAmount.Value),
	}
	if ms.AllowanceTotalAmount != nil {
		inv.Totals.AllowanceTotalAmount = parseAmountCents(ms.AllowanceTotalAmount.Value)
	}
	if ms.ChargeTotalAmount != nil {
		inv.Totals.ChargeTotalAmount = parseAmountCents(ms.ChargeTotalAmount.Value)
	}
	if ms.TotalPrepaidAmount != nil {
		inv.Totals.PrepaidAmount = parseAmountCents(ms.TotalPrepaidAmount.Value)
	}
	if ms.RoundingAmount != nil {
		inv.Totals.RoundingAmount = parseAmountCents(ms.RoundingAmount.Value)
	}
	for _, tt := range ms.TaxTotalAmount {
		if tt.CurrencyID == string(inv.CurrencyCode) {
			inv.Totals.TaxAmount = parseAmountCents(tt.Amount)
		} else {
			inv.Totals.TaxAmountCurrency = parseAmountCents(tt.Amount)
		}
	}

	if settlement.InvoiceReferencedDocument != nil {
		ref := en16931.PrecedingInvoiceReference{
			Number: settlement.InvoiceReferencedDocument.IssuerAssignedID,
		}
		if settlement.InvoiceReferencedDocument.FormattedIssueDateTime != nil {
			d, err := parseCIIDate(*settlement.InvoiceReferencedDocument.FormattedIssueDateTime)
			if err == nil {
				ref.IssueDate = &d
			}
		}
		inv.PrecedingInvoices = append(inv.PrecedingInvoices, ref)
	}

	if settlement.ReceivableSpecifiedTradeAccountingAccount != nil {
		inv.AccountingCost = settlement.ReceivableSpecifiedTradeAccountingAccount.ID
	}

	for _, line := range txn.Lines {
		invLine, err := lineFromCII(line)
		if err != nil {
			return nil, fmt.Errorf("cii: parse line %s: %w", line.AssociatedDocumentLineDocument.LineID, err)
		}
		inv.Lines = append(inv.Lines, *invLine)
	}

	for _, doc := range agreement.AdditionalReferencedDocuments {
		ad := en16931.AdditionalDocument{
			ID:       doc.IssuerAssignedID,
			Location: doc.URIID,
		}
		if doc.Name != "" {
			ad.Description = doc.Name
		}
		if doc.AttachmentBinaryObject != nil {
			ad.Content = doc.AttachmentBinaryObject.Value
			ad.MIMECode = doc.AttachmentBinaryObject.MimeCode
			ad.Filename = doc.AttachmentBinaryObject.Filename
		}
		inv.AdditionalDocuments = append(inv.AdditionalDocuments, ad)
	}

	return inv, nil
}

func partyFromCII(tp TradeParty) en16931.Party {
	p := en16931.Party{
		Name: tp.Name,
	}

	for _, id := range tp.ID {
		p.Identifiers = append(p.Identifiers, en16931.PartyIdentifier{
			ID:       id.Value,
			SchemeID: id.SchemeID,
		})
	}
	for _, gid := range tp.GlobalID {
		p.Identifiers = append(p.Identifiers, en16931.PartyIdentifier{
			ID:       gid.Value,
			SchemeID: gid.SchemeID,
		})
	}

	if tp.SpecifiedLegalOrganization != nil {
		if tp.SpecifiedLegalOrganization.ID != nil {
			p.LegalRegistrationID = tp.SpecifiedLegalOrganization.ID.Value
			p.LegalRegistrationSchemeID = tp.SpecifiedLegalOrganization.ID.SchemeID
		}
		p.TradingName = tp.SpecifiedLegalOrganization.TradingName
	}

	for _, tr := range tp.SpecifiedTaxRegistration {
		if tr.ID.SchemeID == "VA" {
			p.VATIdentifier = tr.ID.Value
		} else if tr.ID.SchemeID == "FC" {
			p.TaxRegistrationID = tr.ID.Value
		}
	}

	if tp.URIUniversalCommunication != nil && tp.URIUniversalCommunication.URIID != nil {
		p.ElectronicAddress = &en16931.ElectronicAddress{
			Address:  tp.URIUniversalCommunication.URIID.Value,
			SchemeID: tp.URIUniversalCommunication.URIID.SchemeID,
		}
	}

	addr := tp.PostalTradeAddress
	p.Address = en16931.PostalAddress{
		Line1:              addr.LineOne,
		Line2:              addr.LineTwo,
		Line3:              addr.LineThree,
		City:               addr.CityName,
		PostCode:           addr.PostcodeCode,
		CountryCode:        en16931.CountryCode(addr.CountryID),
		CountrySubdivision: addr.CountrySubDivisionName,
	}

	if tp.DefinedTradeContact != nil {
		c := &en16931.Contact{
			Name: tp.DefinedTradeContact.PersonName,
		}
		if tp.DefinedTradeContact.Telephone != nil {
			c.Telephone = tp.DefinedTradeContact.Telephone.Complete
		}
		if tp.DefinedTradeContact.Email != nil && tp.DefinedTradeContact.Email.URIID != nil {
			c.Email = tp.DefinedTradeContact.Email.URIID.Value
		}
		p.Contact = c
	}

	return p
}

func lineFromCII(line SupplyChainTradeLineItem) (*en16931.InvoiceLine, error) {
	il := &en16931.InvoiceLine{
		ID:       line.AssociatedDocumentLineDocument.LineID,
		Quantity: en16931.Decimal(line.SpecifiedLineTradeDelivery.BilledQuantity.Value),
		UnitCode: en16931.UnitCode(line.SpecifiedLineTradeDelivery.BilledQuantity.UnitCode),
	}

	if len(line.AssociatedDocumentLineDocument.Notes) > 0 {
		il.Note = line.AssociatedDocumentLineDocument.Notes[0].Content
	}

	il.NetAmount = parseAmountCents(line.SpecifiedLineTradeSettlement.SpecifiedTradeSettlementLineMonetarySummation.LineTotalAmount.Value)

	agreement := line.SpecifiedLineTradeAgreement
	il.Price = en16931.PriceDetails{
		NetPrice: parseAmountCents(agreement.NetPriceProductTradePrice.ChargeAmount.Value),
	}
	if agreement.GrossPriceProductTradePrice != nil {
		il.Price.GrossPrice = parseAmountCents(agreement.GrossPriceProductTradePrice.ChargeAmount.Value)
	}
	if agreement.NetPriceProductTradePrice.BasisQuantity != nil {
		il.Price.BaseQuantity = en16931.Decimal(agreement.NetPriceProductTradePrice.BasisQuantity.Value)
		il.Price.BaseQuantityUnitCode = en16931.UnitCode(agreement.NetPriceProductTradePrice.BasisQuantity.UnitCode)
	}

	if agreement.BuyerOrderReferencedDocument != nil {
		il.OrderLineReference = agreement.BuyerOrderReferencedDocument.IssuerAssignedID
	}

	tax := line.SpecifiedLineTradeSettlement.ApplicableTradeTax
	il.Tax = en16931.LineTax{
		CategoryCode: en16931.TaxCategoryCode(tax.CategoryCode),
		Rate:         parseRateBasisPoints(tax.RateApplicablePercent),
	}

	product := line.SpecifiedTradeProduct
	il.Item = en16931.ItemInfo{
		Name:        product.Name,
		Description: product.Description,
		SellerID:    product.SellerAssignedID,
		BuyerID:     product.BuyerAssignedID,
	}
	if product.GlobalID != nil {
		il.Item.StandardID = product.GlobalID.Value
		il.Item.StandardSchemeID = product.GlobalID.SchemeID
	}
	if product.OriginTradeCountry != nil {
		il.Item.CountryOfOrigin = en16931.CountryCode(product.OriginTradeCountry.ID)
	}
	for _, pc := range product.ApplicableProductCharacteristic {
		il.Item.Attributes = append(il.Item.Attributes, en16931.ItemAttribute{
			Name:  pc.Description,
			Value: pc.Value,
		})
	}
	for _, cls := range product.DesignatedProductClassification {
		il.Item.ClassificationIDs = append(il.Item.ClassificationIDs, en16931.ItemClassification{
			ID:       cls.ClassCode.Value,
			SchemeID: cls.ClassCode.SchemeID,
		})
	}

	for _, ac := range line.SpecifiedLineTradeSettlement.SpecifiedTradeAllowanceCharge {
		lac := en16931.LineAllowanceCharge{
			IsCharge:   ac.ChargeIndicator.Indicator,
			Amount:     parseAmountCents(ac.ActualAmount.Value),
			Reason:     ac.Reason,
			ReasonCode: ac.ReasonCode,
		}
		if ac.BasisAmount != nil {
			ba := parseAmountCents(ac.BasisAmount.Value)
			lac.BaseAmount = &ba
		}
		if ac.CalculationPercent != "" {
			pct := parseRateBasisPoints(ac.CalculationPercent)
			lac.Percentage = &pct
		}
		if lac.IsCharge {
			il.Charges = append(il.Charges, lac)
		} else {
			il.Allowances = append(il.Allowances, lac)
		}
	}

	if line.SpecifiedLineTradeSettlement.BillingSpecifiedPeriod != nil {
		il.Period = periodFromCII(line.SpecifiedLineTradeSettlement.BillingSpecifiedPeriod)
	}

	if line.SpecifiedLineTradeSettlement.ReceivableSpecifiedTradeAccountingAccount != nil {
		il.AccountingCost = line.SpecifiedLineTradeSettlement.ReceivableSpecifiedTradeAccountingAccount.ID
	}

	return il, nil
}

func documentAllowanceChargeFromCII(ac TradeAllowanceCharge) en16931.DocumentAllowanceCharge {
	dac := en16931.DocumentAllowanceCharge{
		IsCharge:   ac.ChargeIndicator.Indicator,
		Amount:     parseAmountCents(ac.ActualAmount.Value),
		Reason:     ac.Reason,
		ReasonCode: ac.ReasonCode,
	}
	if ac.BasisAmount != nil {
		ba := parseAmountCents(ac.BasisAmount.Value)
		dac.BaseAmount = &ba
	}
	if ac.CalculationPercent != "" {
		pct := parseRateBasisPoints(ac.CalculationPercent)
		dac.Percentage = &pct
	}
	if ac.CategoryTradeTax != nil {
		dac.TaxCategoryCode = en16931.TaxCategoryCode(ac.CategoryTradeTax.CategoryCode)
		dac.TaxRate = parseRateBasisPoints(ac.CategoryTradeTax.RateApplicablePercent)
	}
	return dac
}

func periodFromCII(p *Period) *en16931.InvoicingPeriod {
	if p == nil {
		return nil
	}
	ip := &en16931.InvoicingPeriod{}
	if p.StartDateTime != nil {
		d, err := parseCIIDate(*p.StartDateTime)
		if err == nil {
			ip.StartDate = &d
		}
	}
	if p.EndDateTime != nil {
		d, err := parseCIIDate(*p.EndDateTime)
		if err == nil {
			ip.EndDate = &d
		}
	}
	return ip
}

func parseCIIDate(dt DateTime) (time.Time, error) {
	s := dt.DateTimeString.Value
	format := dt.DateTimeString.Format
	switch format {
	case "102":
		return time.Parse("20060102", s)
	case "610":
		return time.Parse("200601", s)
	case "616":
		return time.Parse("2006W02", s)
	default:
		return time.Parse("20060102", s)
	}
}

func parseAmountCents(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int64(f * 100)
}

func parseRateBasisPoints(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return int(f * 100)
}
