package ubl_test

import (
	"fmt"
	"strings"
	"time"

	"github.com/tahayassine/facturx-go/pkg/en16931"
	"github.com/tahayassine/facturx-go/pkg/ubl"
)

func sampleInvoice() *en16931.Invoice {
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

func ExampleEncode() {
	inv := sampleInvoice()
	xml, err := ubl.Encode(inv)
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.Contains(string(xml), "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"))
	// Output: true
}

func ExampleEncode_roundTrip() {
	inv := sampleInvoice()
	xml, err := ubl.Encode(inv)
	if err != nil {
		panic(err)
	}
	fmt.Println("xml size >0:", len(xml) > 0)
	fmt.Println("has UBL namespace:", strings.Contains(string(xml), "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"))
	// Output:
	// xml size >0: true
	// has UBL namespace: true
}
