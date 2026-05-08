package en16931_test

import (
	"testing"
	"time"

	"github.com/tahayassine/facturx-go/pkg/en16931"
)

func validInvoice() *en16931.Invoice {
	return &en16931.Invoice{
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
		Lines: []en16931.InvoiceLine{{
			ID:        "1",
			Quantity:  "10",
			UnitCode:  en16931.UnitPiece,
			NetAmount: 100000,
			Price:     en16931.PriceDetails{NetPrice: 10000},
			Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
			Item:      en16931.ItemInfo{Name: "Service de facturation"},
		}},
		TaxBreakdown: []en16931.TaxBreakdown{{
			TaxableAmount: 100000,
			TaxAmount:     20000,
			CategoryCode:  en16931.TaxStandardRate,
			Rate:          en16931.FRVATNormal,
		}},
		Totals: en16931.DocumentTotals{
			LineTotalAmount:    100000,
			TaxExclusiveAmount: 100000,
			TaxAmount:          20000,
			TaxInclusiveAmount: 120000,
			DueAmount:          120000,
		},
	}
}

func TestValidInvoice(t *testing.T) {
	inv := validInvoice()
	result := en16931.Validate(inv)
	if !result.Valid {
		for _, e := range result.Errors {
			t.Errorf("[%s] %s: %s", e.Rule, e.Field, e.Message)
		}
	}
}

func TestBR1_MissingSpecIdentifier(t *testing.T) {
	inv := validInvoice()
	inv.ProcessControl.SpecificationIdentifier = ""
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-1")
}

func TestBR2_MissingNumber(t *testing.T) {
	inv := validInvoice()
	inv.Number = ""
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-2")
}

func TestBR3_MissingIssueDate(t *testing.T) {
	inv := validInvoice()
	inv.IssueDate = time.Time{}
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-3")
}

func TestBR4_InvalidTypeCode(t *testing.T) {
	inv := validInvoice()
	inv.TypeCode = "999"
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-4")
}

func TestBR5_MissingCurrency(t *testing.T) {
	inv := validInvoice()
	inv.CurrencyCode = ""
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-5")
}

func TestBR6_MissingSellerName(t *testing.T) {
	inv := validInvoice()
	inv.Seller.Name = ""
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-6")
}

func TestBR7_MissingBuyerName(t *testing.T) {
	inv := validInvoice()
	inv.Buyer.Name = ""
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-7")
}

func TestBR9_MissingSellerCountry(t *testing.T) {
	inv := validInvoice()
	inv.Seller.Address.CountryCode = ""
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-9")
}

func TestBR11_MissingBuyerCountry(t *testing.T) {
	inv := validInvoice()
	inv.Buyer.Address.CountryCode = ""
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-11")
}

func TestBR12_LineTotalMismatch(t *testing.T) {
	inv := validInvoice()
	inv.Totals.LineTotalAmount = 99999
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-12")
}

func TestBR13_TaxExclusiveMismatch(t *testing.T) {
	inv := validInvoice()
	inv.Totals.TaxExclusiveAmount = 99999
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-13")
}

func TestBR14_TaxInclusiveMismatch(t *testing.T) {
	inv := validInvoice()
	inv.Totals.TaxInclusiveAmount = 999999
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-14")
}

func TestBR15_DueAmountMismatch(t *testing.T) {
	inv := validInvoice()
	inv.Totals.DueAmount = 999999
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-15")
}

func TestBR16_NoLines(t *testing.T) {
	inv := validInvoice()
	inv.Lines = nil
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-16")
}

func TestBR_S05_StandardRateZero(t *testing.T) {
	inv := validInvoice()
	inv.TaxBreakdown[0].Rate = 0
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-S-05")
}

func TestBR_Z_ZeroRateMustBeZero(t *testing.T) {
	inv := validInvoice()
	inv.TaxBreakdown[0].CategoryCode = en16931.TaxZeroRate
	inv.TaxBreakdown[0].Rate = 2000
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-Z-05")
}

func TestBR_E_ExemptNeedsReason(t *testing.T) {
	inv := validInvoice()
	inv.TaxBreakdown[0].CategoryCode = en16931.TaxExempt
	inv.TaxBreakdown[0].Rate = 0
	inv.TaxBreakdown[0].TaxAmount = 0
	inv.Totals.TaxAmount = 0
	inv.Totals.TaxInclusiveAmount = 100000
	inv.Totals.DueAmount = 100000
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-E-10")
}

func TestBR_FR01_FrenchSellerNeedsSIREN(t *testing.T) {
	inv := validInvoice()
	inv.Seller.LegalRegistrationID = ""
	inv.Seller.Identifiers = nil
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-FR-01")
}

func TestBR_CO13_TaxAmountMismatch(t *testing.T) {
	inv := validInvoice()
	inv.Totals.TaxAmount = 99999
	inv.Totals.TaxInclusiveAmount = inv.Totals.TaxExclusiveAmount + 99999
	inv.Totals.DueAmount = inv.Totals.TaxInclusiveAmount
	result := en16931.Validate(inv)
	assertHasError(t, result, "BR-CO-13")
}

func TestMultipleLineInvoice(t *testing.T) {
	inv := validInvoice()
	inv.Lines = append(inv.Lines, en16931.InvoiceLine{
		ID:        "2",
		Quantity:  "5",
		UnitCode:  en16931.UnitHour,
		NetAmount: 50000,
		Price:     en16931.PriceDetails{NetPrice: 10000},
		Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
		Item:      en16931.ItemInfo{Name: "Consulting"},
	})
	inv.Totals.LineTotalAmount = 150000
	inv.Totals.TaxExclusiveAmount = 150000
	inv.TaxBreakdown[0].TaxableAmount = 150000
	inv.TaxBreakdown[0].TaxAmount = 30000
	inv.Totals.TaxAmount = 30000
	inv.Totals.TaxInclusiveAmount = 180000
	inv.Totals.DueAmount = 180000

	result := en16931.Validate(inv)
	if !result.Valid {
		for _, e := range result.Errors {
			t.Errorf("[%s] %s: %s", e.Rule, e.Field, e.Message)
		}
	}
}

func assertHasError(t *testing.T, result *en16931.ValidationResult, rule string) {
	t.Helper()
	if result.Valid {
		t.Errorf("expected validation error %s but invoice was valid", rule)
		return
	}
	for _, e := range result.Errors {
		if e.Rule == rule {
			return
		}
	}
	t.Errorf("expected error %s but got: %v", rule, result.Errors)
}
