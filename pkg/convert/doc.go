// Package convert provides format detection and conversion between all
// supported invoice formats: CII, UBL, Factur-X (PDF), and JSON.
//
// Use [Detect] to identify an invoice format from raw bytes, [Decode] and
// [Encode] for single-direction conversions, or [Convert] for a one-step
// format-to-format pipeline. All conversions go through the canonical
// [en16931.Invoice] model.
package convert
