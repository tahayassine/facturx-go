// Package ubl encodes and decodes Universal Business Language 2.1 (UBL)
// XML invoices as specified by OASIS.
//
// UBL is the second XML syntax allowed by EN 16931, commonly used by
// Peppol and several European e-invoicing networks.
//
// Use [Encode] to serialize an [en16931.Invoice] to UBL XML and [Decode]
// to parse UBL XML back.
package ubl
