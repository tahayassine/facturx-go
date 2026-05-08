package facturx

import (
	"bytes"
	"fmt"
	"html"
	"text/template"
	"time"
)

// xmpData drives the XMP packet template. Fields are HTML-escaped on insertion
// so they never break the surrounding XML structure.
type xmpData struct {
	Title           string
	InvoiceNumber   string
	Producer        string
	CreatorTool     string
	CreateDate      string
	ConformanceLvl  string // "MINIMUM" / "BASIC WL" / "BASIC" / "EN 16931" / "EXTENDED"
	DocumentType    string // "INVOICE" or "ORDER"
	DocumentFile    string // "factur-x.xml"
	Version         string // "1.0"
}

// generateXMP produces a PDF/A-3 + Factur-X compliant XMP metadata packet.
//
// The packet declares:
//   - PDF/A-3 conformance (pdfaid:part=3, pdfaid:conformance=B)
//   - Standard Dublin Core / xmp / pdf metadata (title, producer, dates)
//   - Factur-X namespace with profile/conformance level
//   - PDF/A extension schema declaring the Factur-X namespace (mandatory for
//     veraPDF and the FNFE-MPE validator to accept the custom namespace)
func generateXMP(data xmpData) ([]byte, error) {
	tmpl, err := template.New("xmp").Funcs(template.FuncMap{
		"escape": html.EscapeString,
	}).Parse(xmpTemplate)
	if err != nil {
		return nil, fmt.Errorf("xmp template parse: %w", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, fmt.Errorf("xmp template execute: %w", err)
	}
	return buf.Bytes(), nil
}

// buildXMPForProfile is a convenience builder that turns a Profile + invoice
// metadata into the XMP packet payload.
func buildXMPForProfile(profile Profile, invoiceNumber string, createdAt time.Time) ([]byte, error) {
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	return generateXMP(xmpData{
		Title:          fmt.Sprintf("Facture %s", invoiceNumber),
		InvoiceNumber:  invoiceNumber,
		Producer:       "facturx-go v0.1.0",
		CreatorTool:    "facturx-go",
		CreateDate:     createdAt.UTC().Format("2006-01-02T15:04:05Z"),
		ConformanceLvl: profile.XMPConformanceLevel(),
		DocumentType:   "INVOICE",
		DocumentFile:   "factur-x.xml",
		Version:        "1.0",
	})
}

const xmpTemplate = `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
  <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
    <rdf:Description rdf:about="" xmlns:pdfaid="http://www.aiim.org/pdfa/ns/id/">
      <pdfaid:part>3</pdfaid:part>
      <pdfaid:conformance>B</pdfaid:conformance>
    </rdf:Description>
    <rdf:Description rdf:about="" xmlns:dc="http://purl.org/dc/elements/1.1/">
      <dc:title>
        <rdf:Alt>
          <rdf:li xml:lang="x-default">{{.Title | escape}}</rdf:li>
        </rdf:Alt>
      </dc:title>
      <dc:creator>
        <rdf:Seq>
          <rdf:li>{{.CreatorTool | escape}}</rdf:li>
        </rdf:Seq>
      </dc:creator>
    </rdf:Description>
    <rdf:Description rdf:about="" xmlns:pdf="http://ns.adobe.com/pdf/1.3/">
      <pdf:Producer>{{.Producer | escape}}</pdf:Producer>
    </rdf:Description>
    <rdf:Description rdf:about="" xmlns:xmp="http://ns.adobe.com/xap/1.0/">
      <xmp:CreatorTool>{{.CreatorTool | escape}}</xmp:CreatorTool>
      <xmp:CreateDate>{{.CreateDate}}</xmp:CreateDate>
      <xmp:ModifyDate>{{.CreateDate}}</xmp:ModifyDate>
    </rdf:Description>
    <rdf:Description rdf:about="" xmlns:fx="urn:factur-x:pdfa:CrossIndustryDocument:invoice:1p0#">
      <fx:DocumentType>{{.DocumentType}}</fx:DocumentType>
      <fx:DocumentFileName>{{.DocumentFile}}</fx:DocumentFileName>
      <fx:Version>{{.Version}}</fx:Version>
      <fx:ConformanceLevel>{{.ConformanceLvl}}</fx:ConformanceLevel>
    </rdf:Description>
    <rdf:Description rdf:about=""
        xmlns:pdfaExtension="http://www.aiim.org/pdfa/ns/extension/"
        xmlns:pdfaSchema="http://www.aiim.org/pdfa/ns/schema#"
        xmlns:pdfaProperty="http://www.aiim.org/pdfa/ns/property#">
      <pdfaExtension:schemas>
        <rdf:Bag>
          <rdf:li rdf:parseType="Resource">
            <pdfaSchema:schema>Factur-X PDFA Extension Schema</pdfaSchema:schema>
            <pdfaSchema:namespaceURI>urn:factur-x:pdfa:CrossIndustryDocument:invoice:1p0#</pdfaSchema:namespaceURI>
            <pdfaSchema:prefix>fx</pdfaSchema:prefix>
            <pdfaSchema:property>
              <rdf:Seq>
                <rdf:li rdf:parseType="Resource">
                  <pdfaProperty:name>DocumentFileName</pdfaProperty:name>
                  <pdfaProperty:valueType>Text</pdfaProperty:valueType>
                  <pdfaProperty:category>external</pdfaProperty:category>
                  <pdfaProperty:description>The name of the embedded XML invoice file</pdfaProperty:description>
                </rdf:li>
                <rdf:li rdf:parseType="Resource">
                  <pdfaProperty:name>DocumentType</pdfaProperty:name>
                  <pdfaProperty:valueType>Text</pdfaProperty:valueType>
                  <pdfaProperty:category>external</pdfaProperty:category>
                  <pdfaProperty:description>The type of the document (INVOICE / ORDER)</pdfaProperty:description>
                </rdf:li>
                <rdf:li rdf:parseType="Resource">
                  <pdfaProperty:name>Version</pdfaProperty:name>
                  <pdfaProperty:valueType>Text</pdfaProperty:valueType>
                  <pdfaProperty:category>external</pdfaProperty:category>
                  <pdfaProperty:description>The version of the Factur-X standard</pdfaProperty:description>
                </rdf:li>
                <rdf:li rdf:parseType="Resource">
                  <pdfaProperty:name>ConformanceLevel</pdfaProperty:name>
                  <pdfaProperty:valueType>Text</pdfaProperty:valueType>
                  <pdfaProperty:category>external</pdfaProperty:category>
                  <pdfaProperty:description>The Factur-X profile (MINIMUM / BASIC WL / BASIC / EN 16931 / EXTENDED)</pdfaProperty:description>
                </rdf:li>
              </rdf:Seq>
            </pdfaSchema:property>
          </rdf:li>
        </rdf:Bag>
      </pdfaExtension:schemas>
    </rdf:Description>
  </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>
`
