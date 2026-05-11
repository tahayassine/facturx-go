package en16931_test

import (
	"testing"
	"time"

	"github.com/tahayassine/facturx-go/pkg/en16931"
)

func benchInvoice(lines int) *en16931.Invoice {
	inv := &en16931.Invoice{
		Number:       "FC-2026-0001",
		IssueDate:    time.Date(2026, 5, 7, 0, 0, 0, 0, time.UTC),
		TypeCode:     en16931.TypeCommercialInvoice,
		CurrencyCode: en16931.EUR,
		ProcessControl: en16931.ProcessControl{
			SpecificationIdentifier: "urn:cen.eu:en16931:2017",
		},
		Seller: en16931.Party{
			Name:                "Acme SAS",
			LegalRegistrationID: "12345678901234",
			VATIdentifier:       "FR32123456789",
			ElectronicAddress:   &en16931.ElectronicAddress{Address: "0009:12345678901234", SchemeID: "0009"},
			Address:             en16931.PostalAddress{Line1: "42 rue de la Facturation", City: "Paris", PostCode: "75001", CountryCode: en16931.CountryFR},
		},
		Buyer: en16931.Party{
			Name:          "Client SARL",
			VATIdentifier: "FR21987654321",
			Address:       en16931.PostalAddress{City: "Lyon", PostCode: "69001", CountryCode: en16931.CountryFR},
		},
		TaxBreakdown: []en16931.TaxBreakdown{{
			TaxableAmount: int64(lines) * 10000,
			TaxAmount:     int64(lines) * 2000,
			CategoryCode:  en16931.TaxStandardRate,
			Rate:          en16931.FRVATNormal,
		}},
		Totals: en16931.DocumentTotals{
			LineTotalAmount:    int64(lines) * 10000,
			TaxExclusiveAmount: int64(lines) * 10000,
			TaxAmount:          int64(lines) * 2000,
			TaxInclusiveAmount: int64(lines) * 12000,
			DueAmount:          int64(lines) * 12000,
		},
	}
	for i := 0; i < lines; i++ {
		inv.Lines = append(inv.Lines, en16931.InvoiceLine{
			ID:        en16931.FormatCents(int64(i + 1)),
			Quantity:  "1",
			UnitCode:  en16931.UnitPiece,
			NetAmount: 10000,
			Price:     en16931.PriceDetails{NetPrice: 10000},
			Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
			Item:      en16931.ItemInfo{Name: "Item"},
		})
	}
	return inv
}

func BenchmarkValidate(b *testing.B) {
	inv := benchInvoice(5)
	b.ResetTimer()
	for b.Loop() {
		en16931.Validate(inv)
	}
}

func BenchmarkValidate_50Lines(b *testing.B) {
	inv := benchInvoice(50)
	b.ResetTimer()
	for b.Loop() {
		en16931.Validate(inv)
	}
}
