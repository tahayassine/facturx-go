package convert

import "bytes"

// Detect returns the format of an invoice payload by inspecting its bytes.
//
// Heuristics, in order:
//  1. PDF magic bytes "%PDF-"            -> Factur-X
//  2. Contains "CrossIndustryInvoice"     -> CII
//  3. Contains "Invoice xmlns"            -> UBL
//  4. Starts with "{" or "["              -> JSON (our EN 16931 model)
//
// Returns the detected format and a confidence flag. When confidence is
// false, callers should accept an explicit format hint from the user.
func Detect(data []byte) (Format, bool) {
	if len(data) == 0 {
		return "", false
	}

	// PDF: magic bytes are required at the very start of the file (PDF spec ISO 32000-1 §7.5.2).
	if len(data) >= 5 && bytes.Equal(data[:5], []byte("%PDF-")) {
		return FormatFacturX, true
	}

	// XML detection — look at the first ~2KB to find the root element tag.
	head := data
	if len(head) > 2048 {
		head = data[:2048]
	}

	// CII root (prefixed or default-namespace variant).
	if bytes.Contains(head, []byte("CrossIndustryInvoice")) {
		return FormatCII, true
	}

	// UBL root: <Invoice xmlns="urn:oasis:names:specification:ubl:..."> or <ubl:Invoice ...>.
	if bytes.Contains(head, []byte("urn:oasis:names:specification:ubl:schema:xsd:Invoice")) {
		return FormatUBL, true
	}
	if bytes.Contains(head, []byte("<Invoice ")) || bytes.Contains(head, []byte(":Invoice ")) {
		return FormatUBL, true
	}

	// JSON: trim whitespace then check first significant byte.
	trimmed := bytes.TrimLeft(head, " \t\r\n")
	if len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '[') {
		return FormatJSON, true
	}

	return "", false
}
