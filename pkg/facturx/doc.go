// Package facturx generates and parses Factur-X / ZUGFeRD hybrid PDF invoices.
//
// A Factur-X PDF is a PDF/A-3 document with a CII XML file embedded as an
// associated file (/AF). It carries both a human-readable visual invoice and
// machine-readable structured data.
//
// Five conformance profiles are supported, from [ProfileMinimum] (least data)
// to [ProfileExtended] (most data). Each profile maps to a specific URN
// written into the XMP metadata.
//
// Use [Generate] to create a Factur-X PDF from an [en16931.Invoice], [Parse]
// to extract the invoice back, and [ExtractXML] to recover the raw embedded
// CII XML.
package facturx
