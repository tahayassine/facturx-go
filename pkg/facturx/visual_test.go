package facturx_test

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"golang.org/x/text/encoding/charmap"

	"github.com/tahayassine/facturx-go/pkg/en16931"
	"github.com/tahayassine/facturx-go/pkg/facturx"
)

// sampleInvoice returns a fully-populated invoice for visual tests.
func sampleInvoice() *en16931.Invoice {
	return &en16931.Invoice{
		Number:       "VIS-2026-0001",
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
			Address: en16931.PostalAddress{
				Line1: "42 rue de la Facturation", City: "Paris",
				PostCode: "75001", CountryCode: en16931.CountryFR,
			},
		},
		Buyer: en16931.Party{
			Name:          "Client Exemple SARL",
			VATIdentifier: "FR21987654321",
			Address: en16931.PostalAddress{
				Line1: "10 avenue des Champs-Elysees", City: "Paris",
				PostCode: "75008", CountryCode: en16931.CountryFR,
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
		PaymentTerms: "Paiement a 30 jours",
		Lines: []en16931.InvoiceLine{
			{
				ID: "1", Quantity: "10", UnitCode: en16931.UnitPiece,
				NetAmount: 100000,
				Price:     en16931.PriceDetails{NetPrice: 10000},
				Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
				Item:      en16931.ItemInfo{Name: "Software License monthly"},
			},
			{
				ID: "2", Quantity: "5", UnitCode: en16931.UnitHour,
				NetAmount: 50000,
				Price:     en16931.PriceDetails{NetPrice: 10000},
				Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
				Item:      en16931.ItemInfo{Name: "Integration API personnalisee"},
			},
		},
		TaxBreakdown: []en16931.TaxBreakdown{{
			TaxableAmount: 150000, TaxAmount: 30000,
			CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal,
		}},
		Totals: en16931.DocumentTotals{
			LineTotalAmount: 150000, TaxExclusiveAmount: 150000,
			TaxAmount: 30000, TaxInclusiveAmount: 180000, DueAmount: 180000,
		},
	}
}

func generateTestPDF(t *testing.T) []byte {
	t.Helper()
	pdf, err := facturx.Generate(sampleInvoice(), facturx.GenerateOptions{
		Profile:  facturx.ProfileEN16931,
		Language: "fr",
	})
	if err != nil {
		t.Fatalf("generate PDF: %v", err)
	}
	return pdf
}

// --- 1. Tests de structure PDF ---

func TestPDF_StartsWithHeader(t *testing.T) {
	pdf := generateTestPDF(t)
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.")) {
		t.Errorf("PDF must start with %%PDF-1.x, got: %q", string(pdf[:10]))
	}
}

func TestPDF_EndsWithEOF(t *testing.T) {
	pdf := generateTestPDF(t)
	trimmed := bytes.TrimSpace(pdf)
	if !bytes.HasSuffix(trimmed, []byte("%%EOF")) {
		end := trimmed
		if len(end) > 30 {
			end = end[len(end)-30:]
		}
		t.Errorf("PDF must end with %%%%EOF, got tail: %q", string(end))
	}
}

func TestPDF_HasXrefTable(t *testing.T) {
	pdf := generateTestPDF(t)
	if !bytes.Contains(pdf, []byte("xref\n")) {
		t.Error("PDF must contain xref table")
	}
	if !bytes.Contains(pdf, []byte("startxref\n")) {
		t.Error("PDF must contain startxref offset")
	}
	if !bytes.Contains(pdf, []byte("trailer ")) {
		t.Error("PDF must contain trailer dictionary")
	}
}

func TestPDF_HasCatalog(t *testing.T) {
	pdf := generateTestPDF(t)
	if !bytes.Contains(pdf, []byte("/Type /Catalog")) {
		t.Error("PDF must contain a Catalog object")
	}
	if !bytes.Contains(pdf, []byte("/Type /Pages")) {
		t.Error("PDF must contain a Pages object")
	}
	if !bytes.Contains(pdf, []byte("/Type /Page ")) {
		t.Error("PDF must contain at least one Page object")
	}
}

func TestPDF_HasMediaBoxA4(t *testing.T) {
	pdf := generateTestPDF(t)
	// A4 in PDF points: 595 x 842
	if !bytes.Contains(pdf, []byte("/MediaBox [0 0 595 842]")) {
		t.Error("PDF page must use A4 MediaBox [0 0 595 842]")
	}
}

func TestPDF_HasFontResource(t *testing.T) {
	pdf := generateTestPDF(t)
	if !bytes.Contains(pdf, []byte("/Font")) {
		t.Error("PDF must declare a Font resource")
	}
	if !bytes.Contains(pdf, []byte("/Helvetica")) {
		t.Error("PDF must use Helvetica font")
	}
}

func TestPDF_StreamCountMatchesPageCount(t *testing.T) {
	pdf := generateTestPDF(t)
	// "stream\n" appears both at stream start AND inside "endstream\n",
	// so the start count is total minus endstream occurrences.
	totalStream := bytes.Count(pdf, []byte("stream\n"))
	endStream := bytes.Count(pdf, []byte("endstream\n"))
	startStream := totalStream - endStream

	if startStream == 0 {
		t.Fatal("PDF must contain at least one content stream")
	}
	if startStream != endStream {
		t.Errorf("unbalanced stream/endstream: %d starts vs %d ends", startStream, endStream)
	}
}

// --- 2. Tests de contenu (texte attendu) ---

// extractTextOperators pulls text from PDF content streams by matching `(...) Tj`.
// Each text item is decoded from CP-1252 (WinAnsiEncoding) back to UTF-8 so the
// assertions below can use natural French strings ("Émetteur", "Échéance"…).
func extractTextOperators(pdf []byte) []string {
	re := regexp.MustCompile(`\(((?:[^\\()]|\\.)*)\)\s*Tj`)
	matches := re.FindAllSubmatch(pdf, -1)
	out := make([]string, 0, len(matches))
	dec := charmap.Windows1252.NewDecoder()
	for _, m := range matches {
		decoded, err := dec.Bytes(m[1])
		if err != nil {
			out = append(out, string(m[1]))
			continue
		}
		out = append(out, string(decoded))
	}
	return out
}

func TestPDF_ContainsInvoiceNumber(t *testing.T) {
	pdf := generateTestPDF(t)
	texts := extractTextOperators(pdf)
	joined := strings.Join(texts, "|")
	if !strings.Contains(joined, "VIS-2026-0001") {
		t.Errorf("PDF must contain invoice number 'VIS-2026-0001'. Got: %s", joined)
	}
}

func TestPDF_ContainsSellerAndBuyerNames(t *testing.T) {
	pdf := generateTestPDF(t)
	joined := strings.Join(extractTextOperators(pdf), "|")

	if !strings.Contains(joined, "Acme SAS") {
		t.Errorf("PDF must contain seller name 'Acme SAS'")
	}
	if !strings.Contains(joined, "Client Exemple SARL") {
		t.Errorf("PDF must contain buyer name 'Client Exemple SARL'")
	}
}

func TestPDF_ContainsLineDescriptions(t *testing.T) {
	pdf := generateTestPDF(t)
	joined := strings.Join(extractTextOperators(pdf), "|")

	if !strings.Contains(joined, "Software License monthly") {
		t.Errorf("PDF must contain first line description")
	}
	if !strings.Contains(joined, "Integration API personnalisee") {
		t.Errorf("PDF must contain second line description")
	}
}

func TestPDF_ContainsAmounts(t *testing.T) {
	pdf := generateTestPDF(t)
	joined := strings.Join(extractTextOperators(pdf), "|")

	// Values from sampleInvoice: HT=1500€, TVA=300€, TTC=1800€
	expected := []string{"1500,00", "300,00", "1800,00"}
	for _, want := range expected {
		if !strings.Contains(joined, want) {
			t.Errorf("PDF must contain amount %q. Got: %s", want, joined)
		}
	}
}

func TestPDF_ContainsHeaderLabels(t *testing.T) {
	pdf := generateTestPDF(t)
	joined := strings.Join(extractTextOperators(pdf), "|")

	required := []string{"FACTURE", "Description", "Total HT", "TVA", "Total TTC"}
	for _, label := range required {
		if !strings.Contains(joined, label) {
			t.Errorf("PDF must contain label %q", label)
		}
	}
}

// TestPDF_AccentsAreCP1252Encoded is the regression test for the "ˆmetteur" bug.
// It verifies that French accented labels appear in the PDF stream as their
// proper CP-1252 single-byte form, not as raw UTF-8 multibyte sequences which
// would render as garbled characters in PDF readers.
func TestPDF_AccentsAreCP1252Encoded(t *testing.T) {
	pdf := generateTestPDF(t)

	// "Émetteur" must appear as 0xC9 + "metteur" in the raw PDF bytes.
	winAnsiEmetteur := append([]byte{0xC9}, []byte("metteur")...)
	if !bytes.Contains(pdf, winAnsiEmetteur) {
		t.Errorf("PDF must contain 'Émetteur' encoded as CP-1252 (0xC9 + 'metteur')")
	}

	// And the broken UTF-8 form (0xC3 0x89) MUST NOT appear in a Tj operator.
	utf8Emetteur := append([]byte{0xC3, 0x89}, []byte("metteur")...)
	if bytes.Contains(pdf, utf8Emetteur) {
		t.Errorf("PDF must NOT contain raw UTF-8 'Émetteur' (0xC3 0x89) — that causes the 'ˆmetteur' bug")
	}

	// Verify accents round-trip through the extractor (CP-1252 → UTF-8).
	joined := strings.Join(extractTextOperators(pdf), "|")
	if !strings.Contains(joined, "Émetteur") {
		t.Errorf("extracted text should contain 'Émetteur' after CP-1252→UTF-8 decode. Got: %s", joined)
	}
}

// TestPDF_FontDeclaresWinAnsiEncoding verifies the font dict uses the right encoding.
// Without /Encoding /WinAnsiEncoding, PDF readers fall back to StandardEncoding
// where most accented characters are missing or remapped.
func TestPDF_FontDeclaresWinAnsiEncoding(t *testing.T) {
	pdf := generateTestPDF(t)
	if !bytes.Contains(pdf, []byte("/Encoding /WinAnsiEncoding")) {
		t.Error("font dictionary must declare /Encoding /WinAnsiEncoding for proper accent rendering")
	}
}

// TestPDF_DueDateLabelEncoded tests the "Échéance" label specifically since it's
// an optional field that only appears with a due date — and it has TWO accents.
func TestPDF_DueDateLabelEncoded(t *testing.T) {
	inv := sampleInvoice()
	due := time.Date(2026, 6, 7, 0, 0, 0, 0, time.UTC)
	inv.DueDate = &due

	pdf, err := facturx.Generate(inv, facturx.GenerateOptions{Profile: facturx.ProfileEN16931})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	// "Échéance" → 0xC9 c h 0xE9 a n c e
	winAnsiEcheance := []byte{0xC9, 'c', 'h', 0xE9, 'a', 'n', 'c', 'e'}
	if !bytes.Contains(pdf, winAnsiEcheance) {
		t.Errorf("PDF must contain 'Échéance' encoded as CP-1252")
	}
}

func TestPDF_ContainsSellerVATAndSIRET(t *testing.T) {
	pdf := generateTestPDF(t)
	joined := strings.Join(extractTextOperators(pdf), "|")

	if !strings.Contains(joined, "FR32123456789") {
		t.Errorf("PDF must show seller VAT identifier")
	}
	if !strings.Contains(joined, "12345678901234") {
		t.Errorf("PDF must show seller SIRET")
	}
}

func TestPDF_ContainsIBAN(t *testing.T) {
	pdf := generateTestPDF(t)
	joined := strings.Join(extractTextOperators(pdf), "|")

	if !strings.Contains(joined, "FR7630001007941234567890185") {
		t.Errorf("PDF must contain IBAN for credit transfer")
	}
}

// --- 3. Tests de génération en cas-limite ---

func TestPDF_CreditNoteShowsAvoirTitle(t *testing.T) {
	inv := sampleInvoice()
	inv.TypeCode = en16931.TypeCreditNote

	pdf, err := facturx.Generate(inv, facturx.GenerateOptions{Profile: facturx.ProfileEN16931})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	joined := strings.Join(extractTextOperators(pdf), "|")
	if !strings.Contains(joined, "AVOIR") {
		t.Errorf("Credit note PDF must show 'AVOIR' as title")
	}
	if strings.Contains(joined, "FACTURE|") {
		t.Errorf("Credit note PDF must NOT show 'FACTURE' as title")
	}
}

func TestPDF_MinimumInvoiceStillValid(t *testing.T) {
	// Minimal invoice: one line, no payment instructions, no extras.
	inv := &en16931.Invoice{
		Number:       "MIN-001",
		IssueDate:    time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		TypeCode:     en16931.TypeCommercialInvoice,
		CurrencyCode: en16931.EUR,
		ProcessControl: en16931.ProcessControl{
			SpecificationIdentifier: "urn:cen.eu:en16931:2017",
		},
		Seller: en16931.Party{
			Name: "Vendeur Min",
			Address: en16931.PostalAddress{
				City: "Paris", PostCode: "75001", CountryCode: en16931.CountryFR,
			},
		},
		Buyer: en16931.Party{
			Name: "Acheteur Min",
			Address: en16931.PostalAddress{
				City: "Lyon", PostCode: "69001", CountryCode: en16931.CountryFR,
			},
		},
		Lines: []en16931.InvoiceLine{{
			ID: "1", Quantity: "1", UnitCode: en16931.UnitPiece,
			NetAmount: 1000,
			Price:     en16931.PriceDetails{NetPrice: 1000},
			Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
			Item:      en16931.ItemInfo{Name: "Item"},
		}},
		TaxBreakdown: []en16931.TaxBreakdown{{
			TaxableAmount: 1000, TaxAmount: 200,
			CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal,
		}},
		Totals: en16931.DocumentTotals{
			LineTotalAmount: 1000, TaxExclusiveAmount: 1000,
			TaxAmount: 200, TaxInclusiveAmount: 1200, DueAmount: 1200,
		},
	}

	pdf, err := facturx.Generate(inv, facturx.GenerateOptions{Profile: facturx.ProfileMinimum})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Error("minimum invoice must still produce valid PDF header")
	}
	if !bytes.Contains(pdf, []byte("%%EOF")) {
		t.Error("minimum invoice must still produce EOF marker")
	}
}

func TestPDF_ManyLinesProducesMultiplePages(t *testing.T) {
	inv := sampleInvoice()

	// Add 80 extra lines to force pagination.
	for i := 3; i <= 80; i++ {
		inv.Lines = append(inv.Lines, en16931.InvoiceLine{
			ID: string(rune('0' + i%10)), Quantity: "1", UnitCode: en16931.UnitPiece,
			NetAmount: 1000,
			Price:     en16931.PriceDetails{NetPrice: 1000},
			Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
			Item:      en16931.ItemInfo{Name: "Filler line"},
		})
	}

	pdf, err := facturx.Generate(inv, facturx.GenerateOptions{Profile: facturx.ProfileEN16931})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	pageCount := bytes.Count(pdf, []byte("/Type /Page "))
	if pageCount < 2 {
		t.Errorf("80-line invoice should span multiple pages, got %d", pageCount)
	}

	if !bytes.Contains(pdf, []byte("%%EOF")) {
		t.Error("multi-page PDF must end with EOF")
	}
}

// --- 4. Snapshot pour revue manuelle ---

// TestPDF_WriteVisualSamples generates sample PDFs to /tmp/facturx-visual/
// for manual visual inspection. Run with FACTURX_VISUAL=1 to enable.
//
//	FACTURX_VISUAL=1 go test ./pkg/facturx/ -run TestPDF_WriteVisualSamples -v
func TestPDF_WriteVisualSamples(t *testing.T) {
	if os.Getenv("FACTURX_VISUAL") == "" {
		t.Skip("set FACTURX_VISUAL=1 to write sample PDFs to disk")
	}

	outDir := "/tmp/facturx-visual"
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	cases := []struct {
		name string
		fn   func() *en16931.Invoice
	}{
		{"01_invoice_standard", sampleInvoice},
		{"02_credit_note", func() *en16931.Invoice {
			inv := sampleInvoice()
			inv.TypeCode = en16931.TypeCreditNote
			inv.Number = "AV-2026-0001"
			return inv
		}},
		{"03_invoice_with_due_date", func() *en16931.Invoice {
			inv := sampleInvoice()
			due := time.Date(2026, 6, 7, 0, 0, 0, 0, time.UTC)
			inv.DueDate = &due
			return inv
		}},
		{"04_minimum_invoice", func() *en16931.Invoice {
			return &en16931.Invoice{
				Number: "MIN-001", IssueDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				TypeCode: en16931.TypeCommercialInvoice, CurrencyCode: en16931.EUR,
				ProcessControl: en16931.ProcessControl{SpecificationIdentifier: "urn:cen.eu:en16931:2017"},
				Seller: en16931.Party{
					Name:                "Auto-entrepreneur Marc D.",
					LegalRegistrationID: "12345678901234",
					Address:             en16931.PostalAddress{City: "Paris", PostCode: "75001", CountryCode: en16931.CountryFR},
				},
				Buyer: en16931.Party{
					Name:    "Particulier",
					Address: en16931.PostalAddress{City: "Paris", PostCode: "75002", CountryCode: en16931.CountryFR},
				},
				Lines: []en16931.InvoiceLine{{
					ID: "1", Quantity: "1", UnitCode: en16931.UnitHour,
					NetAmount: 5000,
					Price:     en16931.PriceDetails{NetPrice: 5000},
					Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
					Item:      en16931.ItemInfo{Name: "Prestation conseil"},
				}},
				TaxBreakdown: []en16931.TaxBreakdown{{
					TaxableAmount: 5000, TaxAmount: 1000,
					CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal,
				}},
				Totals: en16931.DocumentTotals{
					LineTotalAmount: 5000, TaxExclusiveAmount: 5000,
					TaxAmount: 1000, TaxInclusiveAmount: 6000, DueAmount: 6000,
				},
			}
		}},
		{"05_many_lines", func() *en16931.Invoice {
			inv := sampleInvoice()
			for i := 3; i <= 50; i++ {
				inv.Lines = append(inv.Lines, en16931.InvoiceLine{
					ID: "filler", Quantity: "1", UnitCode: en16931.UnitPiece,
					NetAmount: 1000,
					Price:     en16931.PriceDetails{NetPrice: 1000},
					Tax:       en16931.LineTax{CategoryCode: en16931.TaxStandardRate, Rate: en16931.FRVATNormal},
					Item:      en16931.ItemInfo{Name: "Article supplementaire"},
				})
			}
			return inv
		}},
	}

	for _, tc := range cases {
		pdf, err := facturx.Generate(tc.fn(), facturx.GenerateOptions{
			Profile: facturx.ProfileEN16931, Language: "fr",
		})
		if err != nil {
			t.Errorf("%s: generate: %v", tc.name, err)
			continue
		}
		path := filepath.Join(outDir, tc.name+".pdf")
		if err := os.WriteFile(path, pdf, 0o644); err != nil {
			t.Errorf("%s: write: %v", tc.name, err)
			continue
		}
		t.Logf("wrote %s (%d bytes)", path, len(pdf))
	}

	t.Logf("\n>>> Open %s to visually review the generated PDFs.", outDir)
}
