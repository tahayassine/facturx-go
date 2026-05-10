# Architecture

## Canonical Model Pattern

All supported formats convert to and from a single canonical representation:
`en16931.Invoice`.

```
                ┌─────────┐
   CII XML ────>│         │────> CII XML
   UBL XML ────>│ Invoice │────> UBL XML
Factur-X PDF ──>│(en16931)│──> Factur-X PDF
      JSON ────>│         │────> JSON
                └─────────┘
                     │
                     v
              Validate (170+ rules)
```

This hub-and-spoke design means:

- Adding a new format requires only two functions: `Decode` (format → Invoice)
  and `Encode` (Invoice → format).
- Validation is format-independent — the same 170+ business rules apply
  regardless of the source format.
- Conversion between any two formats is a simple pipeline:
  `Decode → Validate → Encode`.

## Package Responsibilities

| Package | Role |
|---------|------|
| `pkg/en16931` | Canonical data model, 170+ validation rules, monetary helpers |
| `pkg/cii` | CII XML (UN/CEFACT D16B) encoding and decoding |
| `pkg/ubl` | UBL 2.1 (OASIS) encoding and decoding |
| `pkg/facturx` | Factur-X PDF/A-3 generation and parsing |
| `pkg/convert` | Format detection, high-level conversion pipeline |
| `cmd/cli` | CLI binary wrapping all packages |

## Monetary Representation

All monetary amounts use `int64` in **cents** (1 EUR = 100 cents).
VAT rates use `int` in **basis points** (20.00% = 2000, 5.50% = 550).

This avoids IEEE 754 precision issues inherent to `float64`. The helper
functions `FormatCents`, `ParseCents`, `FormatRate`, and `ParseRate` in
`pkg/en16931` handle decimal string conversions without intermediate floats.

## PDF Generation

The `pkg/facturx` package generates PDFs using raw PDF spec operations
(no external PDF library). A Factur-X PDF contains:

1. A visual invoice layout (text-based, no font embedding yet).
2. An embedded CII XML file as an Associated File (`/AF`).
3. XMP metadata declaring the Factur-X profile and PDF/A-3 markers.

## Dependencies

The library has a single external dependency: `golang.org/x/text` for
encoding helpers. All other functionality uses the Go standard library.
