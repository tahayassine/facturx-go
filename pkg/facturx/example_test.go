package facturx_test

import (
	"fmt"
	"time"

	"github.com/tahayassine/facturx-go/pkg/en16931"
	"github.com/tahayassine/facturx-go/pkg/facturx"
)

func exampleInvoice() *en16931.Invoice {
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

func ExampleGenerate() {
	inv := exampleInvoice()
	pdf, err := facturx.Generate(inv, facturx.GenerateOptions{
		Profile:  facturx.ProfileEN16931,
		Language: "fr",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println("pdf size >0:", len(pdf) > 0)
	// Output: pdf size >0: true
}

func ExampleParse() {
	inv := exampleInvoice()
	pdf, _ := facturx.Generate(inv, facturx.GenerateOptions{
		Profile: facturx.ProfileEN16931,
	})

	parsed, err := facturx.Parse(pdf)
	if err != nil {
		panic(err)
	}
	fmt.Println(parsed.Number)
	// Output: FC-2026-0001
}
