// Package cii encodes and decodes Cross-Industry Invoice (CII) XML
// as specified by UN/CEFACT D16B.
//
// CII is one of the two XML syntaxes allowed by EN 16931 and is the format
// embedded inside Factur-X / ZUGFeRD hybrid PDFs.
//
// Use [Encode] to serialize an [en16931.Invoice] to CII XML and [Decode]
// to parse CII XML back. Namespace prefixes (rsm:, ram:, udt:) are handled
// transparently.
package cii
