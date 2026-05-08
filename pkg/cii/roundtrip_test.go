package cii_test

import (
	"testing"
	"time"

	"github.com/tahayassine/facturx-go/pkg/cii"
	"github.com/tahayassine/facturx-go/pkg/en16931"
)

func TestCIIRoundtrip(t *testing.T) {
	inv := &en16931.Invoice{
		Number:       "FC-2026-0042",
		IssueDate:    time.Date(2026, 5, 7, 0, 0, 0, 0, time.UTC),
		TypeCode:     en16931.TypeCommercialInvoice,
		CurrencyCode: en16931.EUR,
		ProcessControl: en16931.ProcessControl{
			SpecificationIdentifier: "urn:cen.eu:en16931:2017",
		},
		Seller: en16931.Party{
			Name:                "Vendeur Test",
			LegalRegistrationID: "12345678901234",
			VATIdentifier:       "FR32123456789",
			Address: en16931.PostalAddress{
				Line1:       "1 rue du Test",
				City:        "Paris",
				PostCode:    "75001",
				CountryCode: en16931.CountryFR,
			},
		},
		Buyer: en16931.Party{
			Name:          "Acheteur Test",
			VATIdentifier: "FR21987654321",
			Address: en16931.PostalAddress{
				City:        "Lyon",
				PostCode:    "69001",
				CountryCode: en16931.CountryFR,
			},
		},
		Lines: []en16931.InvoiceLine{{
			ID:        "1",
			Quantity:  "2",
			UnitCode:  en16931.UnitPiece,
			NetAmount: 20000,
			Price:     en16931.PriceDetails{NetPrice: 10000},
			Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
			Item:      en16931.ItemInfo{Name: "Widget"},
		}},
		TaxBreakdown: []en16931.TaxBreakdown{{
			TaxableAmount: 20000,
			TaxAmount:     4000,
			CategoryCode:  en16931.TaxStandardRate,
			Rate:          en16931.FRVATNormal,
		}},
		Totals: en16931.DocumentTotals{
			LineTotalAmount:    20000,
			TaxExclusiveAmount: 20000,
			TaxAmount:          4000,
			TaxInclusiveAmount: 24000,
			DueAmount:          24000,
		},
	}

	xmlData, err := cii.Encode(inv)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	if len(xmlData) == 0 {
		t.Fatal("encoded XML is empty")
	}

	decoded, err := cii.Decode(xmlData)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}

	if decoded.Number != inv.Number {
		t.Errorf("number: got %q, want %q", decoded.Number, inv.Number)
	}
	if decoded.TypeCode != inv.TypeCode {
		t.Errorf("type code: got %q, want %q", decoded.TypeCode, inv.TypeCode)
	}
	if decoded.Seller.Name != inv.Seller.Name {
		t.Errorf("seller name: got %q, want %q", decoded.Seller.Name, inv.Seller.Name)
	}
	if decoded.Buyer.Name != inv.Buyer.Name {
		t.Errorf("buyer name: got %q, want %q", decoded.Buyer.Name, inv.Buyer.Name)
	}
	if len(decoded.Lines) != len(inv.Lines) {
		t.Errorf("lines count: got %d, want %d", len(decoded.Lines), len(inv.Lines))
	}
	if decoded.Totals.TaxInclusiveAmount != inv.Totals.TaxInclusiveAmount {
		t.Errorf("tax inclusive: got %d, want %d", decoded.Totals.TaxInclusiveAmount, inv.Totals.TaxInclusiveAmount)
	}
	if decoded.Totals.DueAmount != inv.Totals.DueAmount {
		t.Errorf("due amount: got %d, want %d", decoded.Totals.DueAmount, inv.Totals.DueAmount)
	}

	result := en16931.Validate(decoded)
	if !result.Valid {
		for _, e := range result.Errors {
			t.Errorf("validation after roundtrip: [%s] %s", e.Rule, e.Message)
		}
	}
}

func TestCIIEncodeContainsNamespaces(t *testing.T) {
	inv := &en16931.Invoice{
		Number:       "TEST-001",
		IssueDate:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		TypeCode:     en16931.TypeCommercialInvoice,
		CurrencyCode: en16931.EUR,
		ProcessControl: en16931.ProcessControl{
			SpecificationIdentifier: "urn:cen.eu:en16931:2017",
		},
		Seller: en16931.Party{
			Name:    "Seller",
			Address: en16931.PostalAddress{CountryCode: en16931.CountryFR},
		},
		Buyer: en16931.Party{
			Name:    "Buyer",
			Address: en16931.PostalAddress{CountryCode: en16931.CountryDE},
		},
		Totals: en16931.DocumentTotals{},
	}

	xmlData, err := cii.Encode(inv)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	xml := string(xmlData)
	if !containsStr(xml, "CrossIndustryInvoice") {
		t.Error("XML does not contain CrossIndustryInvoice root element")
	}
	if !containsStr(xml, cii.NSrsm) {
		t.Errorf("XML does not contain rsm namespace: %s", cii.NSrsm)
	}
	if !containsStr(xml, cii.NSram) {
		t.Errorf("XML does not contain ram namespace: %s", cii.NSram)
	}
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
