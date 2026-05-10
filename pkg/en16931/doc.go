// Package en16931 provides the canonical semantic model for electronic invoices
// as defined by the European standard EN 16931-1.
//
// The [Invoice] struct serves as the central pivot: every supported format
// (CII, UBL, Factur-X, JSON) converts to and from this representation.
// Field names follow the EN 16931 Business Term numbering (BT-*, BG-*).
//
// Monetary amounts are stored as int64 cents and VAT rates as int basis points
// (2000 = 20.00%, 550 = 5.50%) to avoid IEEE 754 precision issues.
//
// Call [Validate] to check an invoice against 170+ business rules (BR-*,
// BR-CO-*, BR-FR-*). Use [FormatCents], [ParseCents], [FormatRate] and
// [ParseRate] for safe decimal ↔ integer conversions.
package en16931
