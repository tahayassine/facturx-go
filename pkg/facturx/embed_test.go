package facturx_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/tahayassine/facturx-go/pkg/en16931"
	"github.com/tahayassine/facturx-go/pkg/facturx"
)

// TestPDF_EmbeddedXMLIsPresent verifies the factur-x.xml is actually present in
// the PDF as a CII document. This is the primary functional check that turns
// our "PDF + XML" output into a real Factur-X document.
func TestPDF_EmbeddedXMLIsPresent(t *testing.T) {
	pdf := generateTestPDF(t)

	// The CII root element must appear inside an EmbeddedFile stream.
	if !bytes.Contains(pdf, []byte("CrossIndustryInvoice")) {
		t.Error("PDF must contain the CII XML payload")
	}
	if !bytes.Contains(pdf, []byte("/Type /EmbeddedFile")) {
		t.Error("PDF must contain an EmbeddedFile object")
	}
}

// TestPDF_FileSpecReferencesFacturX verifies the FileSpec dictionary uses the
// expected filename and AFRelationship.
func TestPDF_FileSpecReferencesFacturX(t *testing.T) {
	pdf := generateTestPDF(t)

	if !bytes.Contains(pdf, []byte("/Type /Filespec")) {
		t.Error("PDF must contain a Filespec dictionary")
	}
	if !bytes.Contains(pdf, []byte("/F (factur-x.xml)")) {
		t.Error(`Filespec must declare /F (factur-x.xml)`)
	}
	if !bytes.Contains(pdf, []byte("/UF (factur-x.xml)")) {
		t.Error(`Filespec must declare /UF (factur-x.xml)`)
	}
	if !bytes.Contains(pdf, []byte("/AFRelationship /Data")) {
		t.Error(`Filespec must declare /AFRelationship /Data per Factur-X spec`)
	}
}

// TestPDF_CatalogHasAFArray verifies the document catalog references the
// embedded file via /AF (Associated Files), the modern PDF 2.0 mechanism that
// PDF/A-3 requires.
func TestPDF_CatalogHasAFArray(t *testing.T) {
	pdf := generateTestPDF(t)

	if !bytes.Contains(pdf, []byte("/Type /Catalog")) {
		t.Fatal("PDF must contain a Catalog object")
	}
	if !bytes.Contains(pdf, []byte(" /AF [")) && !bytes.Contains(pdf, []byte("/AF [")) {
		t.Error("Catalog must contain /AF [...] referencing the file spec")
	}
}

// TestPDF_HasNamesEmbeddedFiles verifies the legacy /Names /EmbeddedFiles tree
// is also present, so older PDF readers (Adobe Reader pre-DC, Preview.app) can
// still find the attachment.
func TestPDF_HasNamesEmbeddedFiles(t *testing.T) {
	pdf := generateTestPDF(t)

	if !bytes.Contains(pdf, []byte("/EmbeddedFiles")) {
		t.Error("Catalog must declare /Names /EmbeddedFiles for legacy reader compat")
	}
}

// TestPDF_HasXMPMetadata verifies the document carries an XMP metadata stream
// (mandatory for PDF/A-3).
func TestPDF_HasXMPMetadata(t *testing.T) {
	pdf := generateTestPDF(t)

	if !bytes.Contains(pdf, []byte("/Type /Metadata /Subtype /XML")) {
		t.Error("PDF must contain a Metadata stream")
	}
	if !bytes.Contains(pdf, []byte("<?xpacket begin=")) {
		t.Error("Metadata stream must contain an XMP packet")
	}
}

// TestPDF_XMPDeclaresPDFA3 verifies the XMP packet declares PDF/A-3 conformance.
func TestPDF_XMPDeclaresPDFA3(t *testing.T) {
	pdf := generateTestPDF(t)

	if !bytes.Contains(pdf, []byte("<pdfaid:part>3</pdfaid:part>")) {
		t.Error("XMP must declare pdfaid:part = 3")
	}
	if !bytes.Contains(pdf, []byte("<pdfaid:conformance>B</pdfaid:conformance>")) {
		t.Error("XMP must declare pdfaid:conformance = B")
	}
}

// TestPDF_XMPDeclaresFacturX verifies the XMP packet declares the Factur-X
// profile, file name and version (required by every Factur-X reader).
func TestPDF_XMPDeclaresFacturX(t *testing.T) {
	pdf := generateTestPDF(t)

	required := []string{
		"urn:factur-x:pdfa:CrossIndustryDocument:invoice:1p0#",
		"<fx:DocumentType>INVOICE</fx:DocumentType>",
		"<fx:DocumentFileName>factur-x.xml</fx:DocumentFileName>",
		"<fx:Version>1.0</fx:Version>",
		"<fx:ConformanceLevel>EN 16931</fx:ConformanceLevel>",
	}
	for _, s := range required {
		if !bytes.Contains(pdf, []byte(s)) {
			t.Errorf("XMP must contain %q", s)
		}
	}
}

// TestPDF_XMPHasExtensionSchema verifies the PDF/A extension schema for the
// Factur-X namespace is declared. Without it, veraPDF rejects the document
// because the fx:* namespace is not part of standard PDF/A.
func TestPDF_XMPHasExtensionSchema(t *testing.T) {
	pdf := generateTestPDF(t)

	required := []string{
		"http://www.aiim.org/pdfa/ns/extension/",
		"<pdfaSchema:prefix>fx</pdfaSchema:prefix>",
		"<pdfaProperty:name>DocumentFileName</pdfaProperty:name>",
		"<pdfaProperty:name>ConformanceLevel</pdfaProperty:name>",
	}
	for _, s := range required {
		if !bytes.Contains(pdf, []byte(s)) {
			t.Errorf("XMP extension schema must contain %q", s)
		}
	}
}

// TestPDF_XMPReflectsProfile verifies that changing the profile changes the
// XMP ConformanceLevel value.
func TestPDF_XMPReflectsProfile(t *testing.T) {
	cases := []struct {
		profile facturx.Profile
		want    string
	}{
		{facturx.ProfileMinimum, "<fx:ConformanceLevel>MINIMUM</fx:ConformanceLevel>"},
		{facturx.ProfileBasicWL, "<fx:ConformanceLevel>BASIC WL</fx:ConformanceLevel>"},
		{facturx.ProfileBasic, "<fx:ConformanceLevel>BASIC</fx:ConformanceLevel>"},
		{facturx.ProfileEN16931, "<fx:ConformanceLevel>EN 16931</fx:ConformanceLevel>"},
		{facturx.ProfileExtended, "<fx:ConformanceLevel>EXTENDED</fx:ConformanceLevel>"},
	}

	inv := sampleInvoice()
	for _, tc := range cases {
		pdf, err := facturx.Generate(inv, facturx.GenerateOptions{Profile: tc.profile})
		if err != nil {
			t.Errorf("%s: %v", tc.profile, err)
			continue
		}
		if !bytes.Contains(pdf, []byte(tc.want)) {
			t.Errorf("%s profile: XMP must contain %q", tc.profile, tc.want)
		}
	}
}

// TestPDF_ParseExtractsEmbeddedXML is the round-trip test: generate a PDF,
// then call facturx.Parse to extract the invoice back from the embedded XML.
// This proves the embedding is reachable by every Factur-X parser, not just
// our own bytes.Contains assertions.
func TestPDF_ParseExtractsEmbeddedXML(t *testing.T) {
	original := sampleInvoice()
	pdf, err := facturx.Generate(original, facturx.GenerateOptions{
		Profile: facturx.ProfileEN16931,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	parsed, err := facturx.Parse(pdf)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if parsed.Number != original.Number {
		t.Errorf("number: got %q, want %q", parsed.Number, original.Number)
	}
	if parsed.Seller.Name != original.Seller.Name {
		t.Errorf("seller name: got %q, want %q", parsed.Seller.Name, original.Seller.Name)
	}
	if parsed.Totals.TaxInclusiveAmount != original.Totals.TaxInclusiveAmount {
		t.Errorf("tax inclusive: got %d, want %d",
			parsed.Totals.TaxInclusiveAmount, original.Totals.TaxInclusiveAmount)
	}
}

// TestPDF_EmbeddedXMLIsValidEN16931 verifies that the XML extracted from the
// PDF is itself valid against EN 16931 — closing the loop end-to-end.
func TestPDF_EmbeddedXMLIsValidEN16931(t *testing.T) {
	pdf, err := facturx.Generate(sampleInvoice(), facturx.GenerateOptions{
		Profile: facturx.ProfileEN16931,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	parsed, err := facturx.Parse(pdf)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	result := en16931.Validate(parsed)
	if !result.Valid {
		for _, e := range result.Errors {
			t.Errorf("[%s] %s: %s", e.Rule, e.Field, e.Message)
		}
	}
}

// TestPDF_StructureIntegrity makes sure the new embedding code did not break
// the basic PDF structure (xref, trailer, EOF still parsable).
func TestPDF_StructureIntegrity(t *testing.T) {
	pdf := generateTestPDF(t)

	if !bytes.HasPrefix(pdf, []byte("%PDF-1.")) {
		t.Error("PDF lost its header")
	}
	if !bytes.HasSuffix(bytes.TrimSpace(pdf), []byte("%%EOF")) {
		t.Error("PDF lost its EOF marker")
	}
	if !bytes.Contains(pdf, []byte("xref\n")) {
		t.Error("PDF lost its xref table")
	}
	if !bytes.Contains(pdf, []byte("startxref\n")) {
		t.Error("PDF lost its startxref offset")
	}
}

// TestPDF_EmbeddingDoesNotInflateSize is a sanity check: the PDF should grow
// roughly by the size of the embedded XML + ~3 KB of XMP metadata, not 10x.
func TestPDF_EmbeddingDoesNotInflateSize(t *testing.T) {
	pdf := generateTestPDF(t)
	xml, err := facturx.GenerateXML(sampleInvoice())
	if err != nil {
		t.Fatalf("generate xml: %v", err)
	}

	// Visual PDF (without XML/XMP) is around 2.5 KB. With ~5 KB of CII XML
	// and ~3.5 KB of XMP, total should land in the 9-15 KB range.
	pdfSize := len(pdf)
	xmlSize := len(xml)

	if pdfSize > xmlSize*5 {
		t.Errorf("PDF size %d looks wildly inflated vs XML %d (>5x)", pdfSize, xmlSize)
	}
	if pdfSize < xmlSize {
		t.Errorf("PDF size %d is smaller than its XML payload %d — embedding likely failed", pdfSize, xmlSize)
	}
}

// TestPDF_GeneratedAtPreservedInXMP makes sure the create date written into
// the XMP packet is in proper ISO 8601 format (YYYY-MM-DDTHH:MM:SSZ).
func TestPDF_GeneratedAtPreservedInXMP(t *testing.T) {
	pdf, err := facturx.Generate(sampleInvoice(), facturx.GenerateOptions{
		Profile: facturx.ProfileEN16931,
	})
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	idx := bytes.Index(pdf, []byte("<xmp:CreateDate>"))
	if idx == -1 {
		t.Fatal("XMP must contain xmp:CreateDate")
	}
	end := bytes.Index(pdf[idx:], []byte("</xmp:CreateDate>"))
	if end == -1 {
		t.Fatal("malformed xmp:CreateDate element")
	}
	dateStr := string(pdf[idx+len("<xmp:CreateDate>") : idx+end])
	if _, err := time.Parse("2006-01-02T15:04:05Z", dateStr); err != nil {
		t.Errorf("xmp:CreateDate %q is not a valid ISO 8601 timestamp: %v", dateStr, err)
	}
}

// TestPDF_HasMarkInfoAndLang verifies the catalog declares the marked-content
// flag and a language code — both required for accessibility-compliant PDF/A.
func TestPDF_HasMarkInfoAndLang(t *testing.T) {
	pdf := generateTestPDF(t)

	if !bytes.Contains(pdf, []byte("/MarkInfo << /Marked true >>")) {
		t.Error("Catalog must declare /MarkInfo << /Marked true >>")
	}
	if !strings.Contains(string(pdf), "/Lang (fr-FR)") {
		t.Error("Catalog must declare /Lang for accessibility")
	}
}
