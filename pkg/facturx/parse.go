package facturx

import (
	"bytes"
	"fmt"
	"regexp"

	"github.com/tahayassine/facturx-go/pkg/cii"
	"github.com/tahayassine/facturx-go/pkg/en16931"
)

// Parse extracts the CII XML from a Factur-X PDF and decodes it
// into an EN 16931 Invoice.
func Parse(pdfData []byte) (*en16931.Invoice, error) {
	xmlData, err := ExtractXML(pdfData)
	if err != nil {
		return nil, fmt.Errorf("facturx: extract XML: %w", err)
	}
	return cii.Decode(xmlData)
}

// ExtractXML extracts the embedded factur-x.xml from a Factur-X PDF.
//
// PDF documents store every binary blob (including embedded files like our
// CII XML, the XMP metadata, and page content streams) between `stream\n` and
// `\nendstream` markers. We walk every stream in the file and return the
// first one whose payload contains the CII root element.
//
// This is more robust than a global bytes.Index lookup because:
//   - The XMP packet also looks like XML and can confuse naive scans
//   - Page content streams may legitimately contain `<` characters
//   - It works regardless of where the embedded file sits in the object table
func ExtractXML(pdfData []byte) ([]byte, error) {
	// We accept both prefixed and unprefixed CII root elements:
	//   <rsm:CrossIndustryInvoice ...>   (canonical Factur-X)
	//   <CrossIndustryInvoice ...>       (default-namespace variant)
	// The substring "CrossIndustryInvoice" is unique enough to identify the doc.
	ciiMarker := []byte("CrossIndustryInvoice")

	// PDF spec allows "stream\n", "stream\r\n", or "stream\r" as the opener;
	// likewise "endstream" can be preceded by any of those. We accept all forms.
	streamRe := regexp.MustCompile(`(?s)stream\r?\n(.*?)\r?\nendstream`)

	for _, m := range streamRe.FindAllSubmatchIndex(pdfData, -1) {
		body := pdfData[m[2]:m[3]]
		if !bytes.Contains(body, ciiMarker) {
			continue
		}
		// Avoid matching the XMP packet, which mentions the Factur-X namespace
		// (urn:factur-x:pdfa:CrossIndustryDocument:invoice:1p0#) but is not CII.
		if bytes.Contains(body, []byte("<x:xmpmeta")) || bytes.Contains(body, []byte("<?xpacket")) {
			continue
		}

		startIdx := bytes.Index(body, []byte("<?xml"))
		if startIdx == -1 {
			// No XML declaration → fall back to the root element, prefixed or not.
			if i := bytes.Index(body, []byte("<rsm:CrossIndustryInvoice")); i != -1 {
				startIdx = i
			} else {
				startIdx = bytes.Index(body, []byte("<CrossIndustryInvoice"))
			}
		}
		if startIdx == -1 {
			continue
		}

		// The closing tag matches whatever prefix variant the document uses.
		var endTag []byte
		if i := bytes.Index(body, []byte("</rsm:CrossIndustryInvoice>")); i != -1 {
			endTag = []byte("</rsm:CrossIndustryInvoice>")
		} else {
			endTag = []byte("</CrossIndustryInvoice>")
		}
		endIdx := bytes.Index(body[startIdx:], endTag)
		if endIdx == -1 {
			return nil, fmt.Errorf("CII stream is truncated (missing closing tag)")
		}
		return body[startIdx : startIdx+endIdx+len(endTag)], nil
	}

	return nil, fmt.Errorf("no embedded CII XML found in PDF")
}

// DetectProfile attempts to determine the Factur-X profile from PDF metadata
// or from the embedded XML's specification identifier.
func DetectProfile(pdfData []byte) (Profile, error) {
	xmlData, err := ExtractXML(pdfData)
	if err != nil {
		return 0, err
	}
	return DetectProfileFromXML(xmlData)
}

// DetectProfileFromXML determines the Factur-X profile from CII XML.
func DetectProfileFromXML(xmlData []byte) (Profile, error) {
	re := regexp.MustCompile(`<ram:ID>(urn:[^<]+)</ram:ID>`)
	matches := re.FindSubmatch(xmlData)
	if len(matches) < 2 {
		return ProfileEN16931, nil
	}

	urn := string(matches[1])
	profile, ok := ProfileFromURN(urn)
	if !ok {
		return ProfileEN16931, fmt.Errorf("unknown specification identifier: %s", urn)
	}
	return profile, nil
}
