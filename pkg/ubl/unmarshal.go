package ubl

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/tahayassine/facturx-go/pkg/en16931"
)

// Decode parses UBL 2.1 XML bytes into an EN 16931 Invoice.
func Decode(data []byte) (*en16931.Invoice, error) {
	var doc Invoice
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("ubl: unmarshal XML: %w", err)
	}
	return fromUBL(&doc)
}

func fromUBL(doc *Invoice) (*en16931.Invoice, error) {
	inv := &en16931.Invoice{
		Number:         doc.ID,
		TypeCode:       en16931.InvoiceTypeCode(doc.InvoiceTypeCode),
		CurrencyCode:   en16931.CurrencyCode(doc.DocumentCurrencyCode),
		BuyerReference: doc.BuyerReference,
		AccountingCost: doc.AccountingCost,
	}

	if doc.TaxCurrencyCode != "" {
		inv.TaxCurrencyCode = en16931.CurrencyCode(doc.TaxCurrencyCode)
	}

	inv.ProcessControl = en16931.ProcessControl{
		SpecificationIdentifier: doc.CustomizationID,
		BusinessProcessType:     doc.ProfileID,
	}

	issueDate, err := time.Parse("2006-01-02", doc.IssueDate)
	if err != nil {
		return nil, fmt.Errorf("ubl: parse issue date: %w", err)
	}
	inv.IssueDate = issueDate

	if doc.DueDate != "" {
		d, err := time.Parse("2006-01-02", doc.DueDate)
		if err == nil {
			inv.DueDate = &d
		}
	}

	if doc.TaxPointDate != "" {
		d, err := time.Parse("2006-01-02", doc.TaxPointDate)
		if err == nil {
			inv.TaxPointDate = &d
		}
	}

	for _, n := range doc.Note {
		inv.Notes = append(inv.Notes, en16931.InvoiceNote{Text: n})
	}

	inv.Seller = partyFromUBL(doc.AccountingSupplierParty.Party)
	inv.Buyer = partyFromUBL(doc.AccountingCustomerParty.Party)

	if doc.PayeeParty != nil {
		p := partyFromUBL(*doc.PayeeParty)
		inv.Payee = &en16931.PayeeParty{
			Name:                p.Name,
			LegalRegistrationID: p.LegalRegistrationID,
		}
		if len(p.Identifiers) > 0 {
			inv.Payee.Identifier = &p.Identifiers[0]
		}
	}

	if doc.TaxRepresentativeParty != nil {
		p := partyFromUBL(*doc.TaxRepresentativeParty)
		inv.SellerTaxRepresentative = &en16931.TaxRepresentative{
			Name:          p.Name,
			VATIdentifier: p.VATIdentifier,
			Address:       p.Address,
		}
	}

	if doc.OrderReference != nil {
		inv.OrderReference = doc.OrderReference.ID
		inv.SalesOrderReference = doc.OrderReference.SalesOrderID
	}
	if doc.ContractDocumentReference != nil {
		inv.ContractReference = doc.ContractDocumentReference.ID
	}
	if doc.ProjectReference != nil {
		inv.ProjectReference = doc.ProjectReference.ID
	}
	if doc.DespatchDocumentReference != nil {
		inv.DespatchAdviceReference = doc.DespatchDocumentReference.ID
	}
	if doc.ReceiptDocumentReference != nil {
		inv.ReceivingAdviceReference = doc.ReceiptDocumentReference.ID
	}

	for _, br := range doc.BillingReference {
		ref := en16931.PrecedingInvoiceReference{
			Number: br.InvoiceDocumentReference.ID,
		}
		if br.InvoiceDocumentReference.IssueDate != "" {
			d, err := time.Parse("2006-01-02", br.InvoiceDocumentReference.IssueDate)
			if err == nil {
				ref.IssueDate = &d
			}
		}
		inv.PrecedingInvoices = append(inv.PrecedingInvoices, ref)
	}

	if doc.Delivery != nil {
		del := &en16931.Delivery{}
		if doc.Delivery.ActualDeliveryDate != "" {
			d, err := time.Parse("2006-01-02", doc.Delivery.ActualDeliveryDate)
			if err == nil {
				del.Date = &d
			}
		}
		if doc.Delivery.DeliveryParty != nil {
			del.Name = doc.Delivery.DeliveryParty.PartyName.Name
		}
		if doc.Delivery.DeliveryLocation != nil {
			if doc.Delivery.DeliveryLocation.ID != nil {
				del.LocationID = doc.Delivery.DeliveryLocation.ID.Value
				del.LocationSchemeID = doc.Delivery.DeliveryLocation.ID.SchemeID
			}
			if doc.Delivery.DeliveryLocation.Address != nil {
				a := addressFromUBL(*doc.Delivery.DeliveryLocation.Address)
				del.Address = &a
			}
		}
		inv.Delivery = del
	}

	if len(doc.PaymentMeans) > 0 {
		pm := doc.PaymentMeans[0]
		pi := &en16931.PaymentInstructions{
			TypeCode:              en16931.PaymentMeansCode(pm.PaymentMeansCode),
			Text:                  pm.InstructionNote,
			RemittanceInformation: pm.PaymentID,
		}
		if pm.PayeeFinancialAccount != nil {
			ct := en16931.CreditTransfer{
				AccountID:   pm.PayeeFinancialAccount.ID,
				AccountName: pm.PayeeFinancialAccount.Name,
			}
			if pm.PayeeFinancialAccount.FinancialInstitutionBranch != nil {
				ct.ServiceProviderID = pm.PayeeFinancialAccount.FinancialInstitutionBranch.ID
			}
			pi.CreditTransfers = append(pi.CreditTransfers, ct)
		}
		if pm.CardAccount != nil {
			pi.PaymentCard = &en16931.PaymentCard{
				PAN:        pm.CardAccount.PrimaryAccountNumberID,
				HolderName: pm.CardAccount.HolderName,
			}
		}
		if pm.PaymentMandate != nil {
			dd := &en16931.DirectDebit{MandateReference: pm.PaymentMandate.ID}
			if pm.PaymentMandate.PayerFinancialAccount != nil {
				dd.DebitAccountID = pm.PaymentMandate.PayerFinancialAccount.ID
			}
			pi.DirectDebit = dd
		}
		inv.PaymentInstructions = pi
	}

	if doc.PaymentTerms != nil {
		inv.PaymentTerms = doc.PaymentTerms.Note
	}

	for _, ac := range doc.AllowanceCharge {
		dac := allowanceChargeFromUBL(ac, string(inv.CurrencyCode))
		if dac.IsCharge {
			inv.Charges = append(inv.Charges, dac)
		} else {
			inv.Allowances = append(inv.Allowances, dac)
		}
	}

	for _, tt := range doc.TaxTotal {
		if tt.TaxAmount.CurrencyID == string(inv.CurrencyCode) {
			inv.Totals.TaxAmount = parseAmountCents(tt.TaxAmount.Value)
			for _, ts := range tt.TaxSubtotal {
				tb := en16931.TaxBreakdown{
					TaxableAmount:       parseAmountCents(ts.TaxableAmount.Value),
					TaxAmount:           parseAmountCents(ts.TaxAmount.Value),
					CategoryCode:        en16931.TaxCategoryCode(ts.TaxCategory.ID),
					Rate:                parseRateBasisPoints(ts.TaxCategory.Percent),
					ExemptionReason:     ts.TaxCategory.TaxExemptionReason,
					ExemptionReasonCode: ts.TaxCategory.TaxExemptionReasonCode,
				}
				inv.TaxBreakdown = append(inv.TaxBreakdown, tb)
			}
		} else {
			inv.Totals.TaxAmountCurrency = parseAmountCents(tt.TaxAmount.Value)
		}
	}

	mt := doc.LegalMonetaryTotal
	inv.Totals.LineTotalAmount = parseAmountCents(mt.LineExtensionAmount.Value)
	inv.Totals.TaxExclusiveAmount = parseAmountCents(mt.TaxExclusiveAmount.Value)
	inv.Totals.TaxInclusiveAmount = parseAmountCents(mt.TaxInclusiveAmount.Value)
	inv.Totals.DueAmount = parseAmountCents(mt.PayableAmount.Value)
	if mt.AllowanceTotalAmount != nil {
		inv.Totals.AllowanceTotalAmount = parseAmountCents(mt.AllowanceTotalAmount.Value)
	}
	if mt.ChargeTotalAmount != nil {
		inv.Totals.ChargeTotalAmount = parseAmountCents(mt.ChargeTotalAmount.Value)
	}
	if mt.PrepaidAmount != nil {
		inv.Totals.PrepaidAmount = parseAmountCents(mt.PrepaidAmount.Value)
	}
	if mt.PayableRoundingAmount != nil {
		inv.Totals.RoundingAmount = parseAmountCents(mt.PayableRoundingAmount.Value)
	}

	for _, l := range doc.InvoiceLine {
		inv.Lines = append(inv.Lines, lineFromUBL(l))
	}

	return inv, nil
}

func partyFromUBL(p Party) en16931.Party {
	ep := en16931.Party{
		Address: addressFromUBL(p.PostalAddress),
	}

	if p.PartyLegalEntity != nil {
		ep.Name = p.PartyLegalEntity.RegistrationName
		if p.PartyLegalEntity.CompanyID != nil {
			ep.LegalRegistrationID = p.PartyLegalEntity.CompanyID.Value
			ep.LegalRegistrationSchemeID = p.PartyLegalEntity.CompanyID.SchemeID
		}
		ep.AdditionalLegalInfo = p.PartyLegalEntity.CompanyLegalForm
	}

	if p.PartyName != nil {
		ep.TradingName = p.PartyName.Name
		if ep.Name == "" {
			ep.Name = p.PartyName.Name
		}
	}

	for _, pid := range p.PartyIdentification {
		ep.Identifiers = append(ep.Identifiers, en16931.PartyIdentifier{
			ID:       pid.ID.Value,
			SchemeID: pid.ID.SchemeID,
		})
	}

	for _, pts := range p.PartyTaxScheme {
		if pts.TaxScheme.ID == "VAT" {
			ep.VATIdentifier = pts.CompanyID
		} else {
			ep.TaxRegistrationID = pts.CompanyID
		}
	}

	if p.EndpointID != nil {
		ep.ElectronicAddress = &en16931.ElectronicAddress{
			Address:  p.EndpointID.Value,
			SchemeID: p.EndpointID.SchemeID,
		}
	}

	if p.Contact != nil {
		ep.Contact = &en16931.Contact{
			Name:      p.Contact.Name,
			Telephone: p.Contact.Telephone,
			Email:     p.Contact.ElectronicMail,
		}
	}

	return ep
}

func addressFromUBL(a Address) en16931.PostalAddress {
	pa := en16931.PostalAddress{
		Line1:              a.StreetName,
		Line2:              a.AdditionalStreetName,
		City:               a.CityName,
		PostCode:           a.PostalZone,
		CountryCode:        en16931.CountryCode(a.Country.IdentificationCode),
		CountrySubdivision: a.CountrySubentity,
	}
	if len(a.AddressLine) > 0 {
		pa.Line3 = a.AddressLine[0].Line
	}
	return pa
}

func lineFromUBL(l InvoiceLine) en16931.InvoiceLine {
	il := en16931.InvoiceLine{
		ID:             l.ID,
		Note:           l.Note,
		Quantity:       en16931.Decimal(l.InvoicedQuantity.Value),
		UnitCode:       en16931.UnitCode(l.InvoicedQuantity.UnitCode),
		NetAmount:      parseAmountCents(l.LineExtensionAmount.Value),
		AccountingCost: l.AccountingCost,
		Item: en16931.ItemInfo{
			Name:        l.Item.Name,
			Description: l.Item.Description,
		},
		Tax: en16931.LineTax{
			CategoryCode: en16931.TaxCategoryCode(l.Item.ClassifiedTaxCategory.ID),
			Rate:         parseRateBasisPoints(l.Item.ClassifiedTaxCategory.Percent),
		},
		Price: en16931.PriceDetails{
			NetPrice: parseAmountCents(l.Price.PriceAmount.Value),
		},
	}

	if l.Item.SellersItemIdentification != nil {
		il.Item.SellerID = l.Item.SellersItemIdentification.ID
	}
	if l.Item.BuyersItemIdentification != nil {
		il.Item.BuyerID = l.Item.BuyersItemIdentification.ID
	}
	if l.Item.StandardItemIdentification != nil {
		il.Item.StandardID = l.Item.StandardItemIdentification.ID.Value
		il.Item.StandardSchemeID = l.Item.StandardItemIdentification.ID.SchemeID
	}
	if l.Item.OriginCountry != nil {
		il.Item.CountryOfOrigin = en16931.CountryCode(l.Item.OriginCountry.IdentificationCode)
	}
	for _, attr := range l.Item.AdditionalItemProperty {
		il.Item.Attributes = append(il.Item.Attributes, en16931.ItemAttribute{
			Name: attr.Name, Value: attr.Value,
		})
	}
	for _, cls := range l.Item.CommodityClassification {
		il.Item.ClassificationIDs = append(il.Item.ClassificationIDs, en16931.ItemClassification{
			ID:       cls.ItemClassificationCode.Value,
			SchemeID: cls.ItemClassificationCode.SchemeID,
		})
	}

	if l.Price.BaseQuantity != nil {
		il.Price.BaseQuantity = en16931.Decimal(l.Price.BaseQuantity.Value)
		il.Price.BaseQuantityUnitCode = en16931.UnitCode(l.Price.BaseQuantity.UnitCode)
	}
	if l.Price.AllowanceCharge != nil {
		il.Price.Discount = parseAmountCents(l.Price.AllowanceCharge.Amount.Value)
		il.Price.GrossPrice = il.Price.NetPrice + il.Price.Discount
	}

	if l.OrderLineReference != nil {
		il.OrderLineReference = l.OrderLineReference.LineID
	}

	if l.InvoicePeriod != nil {
		il.Period = periodFromUBL(l.InvoicePeriod)
	}

	for _, ac := range l.AllowanceCharge {
		lac := en16931.LineAllowanceCharge{
			IsCharge:   ac.ChargeIndicator == "true",
			Amount:     parseAmountCents(ac.Amount.Value),
			Reason:     ac.AllowanceChargeReason,
			ReasonCode: ac.AllowanceChargeReasonCode,
		}
		if ac.BaseAmount != nil {
			ba := parseAmountCents(ac.BaseAmount.Value)
			lac.BaseAmount = &ba
		}
		if ac.MultiplierFactorNumeric != "" {
			pct := parseRateBasisPoints(ac.MultiplierFactorNumeric)
			lac.Percentage = &pct
		}
		if lac.IsCharge {
			il.Charges = append(il.Charges, lac)
		} else {
			il.Allowances = append(il.Allowances, lac)
		}
	}

	return il
}

func allowanceChargeFromUBL(ac AllowanceCharge, currency string) en16931.DocumentAllowanceCharge {
	dac := en16931.DocumentAllowanceCharge{
		IsCharge:        ac.ChargeIndicator == "true",
		Amount:          parseAmountCents(ac.Amount.Value),
		TaxCategoryCode: en16931.TaxCategoryCode(ac.TaxCategory.ID),
		TaxRate:         parseRateBasisPoints(ac.TaxCategory.Percent),
		Reason:          ac.AllowanceChargeReason,
		ReasonCode:      ac.AllowanceChargeReasonCode,
	}
	if ac.BaseAmount != nil {
		ba := parseAmountCents(ac.BaseAmount.Value)
		dac.BaseAmount = &ba
	}
	if ac.MultiplierFactorNumeric != "" {
		pct := parseRateBasisPoints(ac.MultiplierFactorNumeric)
		dac.Percentage = &pct
	}
	return dac
}

func periodFromUBL(p *Period) *en16931.InvoicingPeriod {
	if p == nil {
		return nil
	}
	ip := &en16931.InvoicingPeriod{}
	if p.StartDate != "" {
		d, err := time.Parse("2006-01-02", p.StartDate)
		if err == nil {
			ip.StartDate = &d
		}
	}
	if p.EndDate != "" {
		d, err := time.Parse("2006-01-02", p.EndDate)
		if err == nil {
			ip.EndDate = &d
		}
	}
	return ip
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
