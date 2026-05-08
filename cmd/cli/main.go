package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/tahayassine/facturx-go/pkg/convert"
	"github.com/tahayassine/facturx-go/pkg/en16931"
	"github.com/tahayassine/facturx-go/pkg/facturx"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "validate":
		cmdValidate()
	case "convert":
		cmdConvert()
	case "generate":
		cmdGenerate()
	case "inspect":
		cmdInspect()
	case "version":
		fmt.Println("facturx v0.1.0")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Fprintln(os.Stderr, `Usage: facturx <command> [options]

Commands:
  validate   Validate an invoice against EN 16931 rules
  convert    Convert between CII, UBL, and Factur-X formats
  generate   Generate a sample Factur-X invoice
  inspect    Show invoice details from a file
  version    Print version information

Examples:
  facturx validate invoice.xml
  facturx convert --from=ubl --to=cii invoice.xml
  facturx generate --output=facture.pdf
  facturx inspect facture.pdf`)
}

func cmdValidate() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: facturx validate <file> [--format=cii|ubl|facturx]")
		os.Exit(1)
	}

	file := os.Args[2]
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}

	format := detectFormat(data, file)

	inv, err := convert.Decode(data, format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing %s: %v\n", format, err)
		os.Exit(1)
	}

	result := en16931.Validate(inv)
	if result.Valid {
		fmt.Printf("OK — invoice %s is valid EN 16931 (%d lines, %s %s)\n",
			inv.Number, len(inv.Lines), centsToStr(inv.Totals.TaxInclusiveAmount), inv.CurrencyCode)
		return
	}

	fmt.Printf("INVALID — %d error(s) found:\n", len(result.Errors))
	for _, e := range result.Errors {
		fmt.Printf("  [%s] %s: %s\n", e.Rule, e.Field, e.Message)
	}
	os.Exit(1)
}

func cmdConvert() {
	if len(os.Args) < 5 {
		fmt.Fprintln(os.Stderr, "usage: facturx convert --from=FORMAT --to=FORMAT <file>")
		os.Exit(1)
	}

	var fromStr, toStr, file string
	for _, arg := range os.Args[2:] {
		if len(arg) > 7 && arg[:7] == "--from=" {
			fromStr = arg[7:]
		} else if len(arg) > 5 && arg[:5] == "--to=" {
			toStr = arg[5:]
		} else {
			file = arg
		}
	}

	if fromStr == "" || toStr == "" || file == "" {
		fmt.Fprintln(os.Stderr, "usage: facturx convert --from=FORMAT --to=FORMAT <file>")
		os.Exit(1)
	}

	from, err := convert.ParseFormat(fromStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid --from: %v\n", err)
		os.Exit(1)
	}
	to, err := convert.ParseFormat(toStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid --to: %v\n", err)
		os.Exit(1)
	}

	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}

	output, err := convert.Convert(data, from, to)
	if err != nil {
		fmt.Fprintf(os.Stderr, "conversion failed: %v\n", err)
		os.Exit(1)
	}

	os.Stdout.Write(output)
}

func cmdGenerate() {
	inv := sampleInvoice()

	result := en16931.Validate(inv)
	if !result.Valid {
		fmt.Fprintf(os.Stderr, "warning: sample invoice has %d validation errors\n", len(result.Errors))
		for _, e := range result.Errors {
			fmt.Fprintf(os.Stderr, "  [%s] %s\n", e.Rule, e.Message)
		}
	}

	pdfData, err := facturx.Generate(inv, facturx.GenerateOptions{
		Profile:  facturx.ProfileEN16931,
		Language: "fr",
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "error generating PDF: %v\n", err)
		os.Exit(1)
	}

	outFile := "facture.pdf"
	for _, arg := range os.Args[2:] {
		if len(arg) > 9 && arg[:9] == "--output=" {
			outFile = arg[9:]
		}
	}

	if err := os.WriteFile(outFile, pdfData, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "error writing file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Generated %s (%d bytes)\n", outFile, len(pdfData))
}

func cmdInspect() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: facturx inspect <file>")
		os.Exit(1)
	}

	file := os.Args[2]
	data, err := os.ReadFile(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading file: %v\n", err)
		os.Exit(1)
	}

	format := detectFormat(data, file)
	inv, err := convert.Decode(data, format)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing: %v\n", err)
		os.Exit(1)
	}

	output, _ := json.MarshalIndent(inv, "", "  ")
	fmt.Println(string(output))
}

func detectFormat(data []byte, filename string) convert.Format {
	if len(data) > 5 && string(data[:5]) == "%PDF-" {
		return convert.FormatFacturX
	}
	for _, arg := range os.Args {
		if len(arg) > 9 && arg[:9] == "--format=" {
			f, err := convert.ParseFormat(arg[9:])
			if err == nil {
				return f
			}
		}
	}
	for i := 0; i < len(data) && i < 2000; i++ {
		if data[i] == '<' {
			rest := string(data[i:])
			if contains(rest, "CrossIndustryInvoice") {
				return convert.FormatCII
			}
			if contains(rest, "Invoice xmlns") || contains(rest, ":Invoice") {
				return convert.FormatUBL
			}
			break
		}
	}
	return convert.FormatCII
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr)
}

func searchString(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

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
			ElectronicAddress: &en16931.ElectronicAddress{
				Address: "0009:12345678901234", SchemeID: "0009",
			},
			Address: en16931.PostalAddress{
				Line1:       "42 rue de la Facturation",
				City:        "Paris",
				PostCode:    "75001",
				CountryCode: en16931.CountryFR,
			},
			Contact: &en16931.Contact{
				Name:      "Service Facturation",
				Email:     "facturation@acme.example",
				Telephone: "+33 1 23 45 67 89",
			},
		},
		Buyer: en16931.Party{
			Name:          "Client Exemple SARL",
			VATIdentifier: "FR21987654321",
			Address: en16931.PostalAddress{
				Line1:       "10 avenue des Champs-Élysées",
				City:        "Paris",
				PostCode:    "75008",
				CountryCode: en16931.CountryFR,
			},
		},
		PaymentInstructions: &en16931.PaymentInstructions{
			TypeCode: en16931.PaymentSEPACreditTrans,
			CreditTransfers: []en16931.CreditTransfer{{
				AccountID:         "FR7630001007941234567890185",
				AccountName:       "Acme SAS",
				ServiceProviderID: "BDFEFRPP",
			}},
		},
		PaymentTerms: "Paiement à 30 jours",
		Lines: []en16931.InvoiceLine{
			{
				ID:        "1",
				Quantity:  "10",
				UnitCode:  en16931.UnitPiece,
				NetAmount: 100000,
				Price:     en16931.PriceDetails{NetPrice: 10000},
				Tax: en16931.LineTax{
					CategoryCode: en16931.TaxStandardRate,
					Rate:         en16931.FRVATNormal,
				},
				Item: en16931.ItemInfo{
					Name:        "Software License — Monthly",
					Description: "Monthly subscription",
				},
			},
			{
				ID:        "2",
				Quantity:  "5",
				UnitCode:  en16931.UnitHour,
				NetAmount: 50000,
				Price:     en16931.PriceDetails{NetPrice: 10000},
				Tax: en16931.LineTax{
					CategoryCode: en16931.TaxStandardRate,
					Rate:         en16931.FRVATNormal,
				},
				Item: en16931.ItemInfo{
					Name: "Intégration API personnalisée",
				},
			},
		},
		TaxBreakdown: []en16931.TaxBreakdown{{
			TaxableAmount: 150000,
			TaxAmount:     30000,
			CategoryCode:  en16931.TaxStandardRate,
			Rate:          en16931.FRVATNormal,
		}},
		Totals: en16931.DocumentTotals{
			LineTotalAmount:    150000,
			TaxExclusiveAmount: 150000,
			TaxAmount:          30000,
			TaxInclusiveAmount: 180000,
			DueAmount:          180000,
		},
	}
}

func centsToStr(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
