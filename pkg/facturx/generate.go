package facturx

import (
	"bytes"
	"fmt"
	"time"

	"github.com/tahayassine/facturx-go/pkg/cii"
	"github.com/tahayassine/facturx-go/pkg/en16931"
)

// GenerateOptions controls Factur-X PDF generation.
type GenerateOptions struct {
	Profile Profile

	// SellerLogo is optional PNG/JPEG logo bytes to include on the invoice.
	SellerLogo []byte

	// Language for the PDF visual layout (default: "fr").
	Language string
}

// Generate creates a Factur-X PDF from an EN 16931 Invoice.
// The PDF contains the visual representation plus the CII XML embedded as
// factur-x.xml via the /AF (Associated Files) mechanism, and an XMP metadata
// block declaring the Factur-X profile and PDF/A-3 conformance markers.
//
// Note: this is "Factur-X compatible" — the XML is properly embedded and
// extractable by every Factur-X parser. Strict PDF/A-3b validation (font
// embedding, output intent) is targeted in a future sprint.
func Generate(inv *en16931.Invoice, opts GenerateOptions) ([]byte, error) {
	if opts.Language == "" {
		opts.Language = "fr"
	}

	xmlData, err := cii.Encode(inv)
	if err != nil {
		return nil, fmt.Errorf("facturx: encode CII XML: %w", err)
	}

	xmpData, err := buildXMPForProfile(opts.Profile, inv.Number, time.Time{})
	if err != nil {
		return nil, fmt.Errorf("facturx: build XMP metadata: %w", err)
	}

	pdfData, err := generateVisualPDF(inv, opts, xmlData, xmpData)
	if err != nil {
		return nil, fmt.Errorf("facturx: generate PDF: %w", err)
	}

	return pdfData, nil
}

// GenerateXML generates only the CII XML for a Factur-X invoice
// (without the PDF wrapper). Useful for testing/validation.
func GenerateXML(inv *en16931.Invoice) ([]byte, error) {
	return cii.Encode(inv)
}

// generateVisualPDF creates the human-readable PDF layer with the CII XML
// embedded as an Associated File and the XMP metadata block attached.
func generateVisualPDF(inv *en16931.Invoice, opts GenerateOptions, ciiXML, xmp []byte) ([]byte, error) {
	var buf bytes.Buffer

	w := &pdfWriter{buf: &buf}
	w.init()

	// Register the embedded factur-x.xml — must use AFRelationship "Data" per
	// the Factur-X spec so PDF readers know it's machine-processable invoice data.
	w.embedFile(embeddedFile{
		name:         "factur-x.xml",
		mimeCode:     "text/xml",
		relationship: "Data",
		description:  "Factur-X CII invoice data",
		modDate:      time.Now().UTC(),
		content:      ciiXML,
	})

	// Register XMP metadata: PDF/A-3 conformance + Factur-X profile declaration.
	w.setMetadata(xmp)

	w.addPage()
	w.setFont("Helvetica", 10)

	// Header
	w.setFont("Helvetica-Bold", 18)
	title := "FACTURE"
	if inv.TypeCode == en16931.TypeCreditNote {
		title = "AVOIR"
	}
	w.text(40, 40, title)

	w.setFont("Helvetica", 10)
	w.text(40, 60, fmt.Sprintf("N° %s", inv.Number))
	w.text(40, 74, fmt.Sprintf("Date : %s", inv.IssueDate.Format("02/01/2006")))
	if inv.DueDate != nil {
		w.text(40, 88, fmt.Sprintf("Échéance : %s", inv.DueDate.Format("02/01/2006")))
	}

	// Seller
	y := 120.0
	w.setFont("Helvetica-Bold", 11)
	w.text(40, y, "Émetteur")
	w.setFont("Helvetica", 9)
	y += 16
	w.text(40, y, inv.Seller.Name)
	y += 12
	if inv.Seller.Address.Line1 != "" {
		w.text(40, y, inv.Seller.Address.Line1)
		y += 12
	}
	w.text(40, y, fmt.Sprintf("%s %s", inv.Seller.Address.PostCode, inv.Seller.Address.City))
	y += 12
	if inv.Seller.VATIdentifier != "" {
		w.text(40, y, fmt.Sprintf("TVA : %s", inv.Seller.VATIdentifier))
		y += 12
	}
	if inv.Seller.LegalRegistrationID != "" {
		w.text(40, y, fmt.Sprintf("SIRET : %s", inv.Seller.LegalRegistrationID))
	}

	// Buyer
	y = 120.0
	w.setFont("Helvetica-Bold", 11)
	w.text(340, y, "Destinataire")
	w.setFont("Helvetica", 9)
	y += 16
	w.text(340, y, inv.Buyer.Name)
	y += 12
	if inv.Buyer.Address.Line1 != "" {
		w.text(340, y, inv.Buyer.Address.Line1)
		y += 12
	}
	w.text(340, y, fmt.Sprintf("%s %s", inv.Buyer.Address.PostCode, inv.Buyer.Address.City))
	y += 12
	if inv.Buyer.VATIdentifier != "" {
		w.text(340, y, fmt.Sprintf("TVA : %s", inv.Buyer.VATIdentifier))
	}

	// Lines table
	y = 260
	w.setFont("Helvetica-Bold", 9)
	headers := []string{"Description", "Qté", "P.U. HT", "TVA %", "Total HT"}
	xs := []float64{40, 280, 340, 410, 470}
	for i, h := range headers {
		w.text(xs[i], y, h)
	}
	y += 4
	w.line(40, y, 555, y)
	y += 12

	w.setFont("Helvetica", 9)
	for _, l := range inv.Lines {
		w.text(xs[0], y, l.Item.Name)
		w.text(xs[1], y, string(l.Quantity))
		w.text(xs[2], y, centsToStr(l.Price.NetPrice))
		w.text(xs[3], y, rateToStr(l.Tax.Rate))
		w.text(xs[4], y, centsToStr(l.NetAmount))
		y += 14
		if y > 720 {
			w.addPage()
			y = 40
		}
	}

	// Totals
	y += 20
	w.line(340, y, 555, y)
	y += 14
	w.setFont("Helvetica", 10)
	w.textRight(460, y, "Total HT :")
	w.text(470, y, centsToStr(inv.Totals.TaxExclusiveAmount))
	y += 14
	w.textRight(460, y, "TVA :")
	w.text(470, y, centsToStr(inv.Totals.TaxAmount))
	y += 14
	w.setFont("Helvetica-Bold", 11)
	w.textRight(460, y, "Total TTC :")
	w.text(470, y, fmt.Sprintf("%s %s", centsToStr(inv.Totals.TaxInclusiveAmount), string(inv.CurrencyCode)))

	if inv.Totals.DueAmount != inv.Totals.TaxInclusiveAmount {
		y += 14
		w.setFont("Helvetica", 10)
		w.textRight(460, y, "Net à payer :")
		w.text(470, y, fmt.Sprintf("%s %s", centsToStr(inv.Totals.DueAmount), string(inv.CurrencyCode)))
	}

	// Payment info
	if inv.PaymentInstructions != nil {
		y += 30
		w.setFont("Helvetica-Bold", 9)
		w.text(40, y, "Modalités de paiement")
		w.setFont("Helvetica", 8)
		y += 12
		if len(inv.PaymentInstructions.CreditTransfers) > 0 {
			ct := inv.PaymentInstructions.CreditTransfers[0]
			w.text(40, y, fmt.Sprintf("IBAN : %s", ct.AccountID))
			y += 12
			if ct.ServiceProviderID != "" {
				w.text(40, y, fmt.Sprintf("BIC : %s", ct.ServiceProviderID))
			}
		}
	}

	if inv.PaymentTerms != "" {
		y += 14
		w.setFont("Helvetica", 8)
		w.text(40, y, inv.PaymentTerms)
	}

	// Footer
	w.setFont("Helvetica", 7)
	w.text(40, 790, fmt.Sprintf("Facture générée le %s — facturx-go", time.Now().Format("02/01/2006")))

	w.finish()

	return buf.Bytes(), nil
}

func centsToStr(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d,%02d €", sign, cents/100, cents%100)
}

func rateToStr(basisPoints int) string {
	whole := basisPoints / 100
	frac := basisPoints % 100
	if frac == 0 {
		return fmt.Sprintf("%d%%", whole)
	}
	return fmt.Sprintf("%d,%02d%%", whole, frac)
}
