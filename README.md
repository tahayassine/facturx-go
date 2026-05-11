# facturx-go

> Go library for French electronic invoicing — Factur-X, CII, UBL, EN 16931.

[![CI](https://github.com/tahayassine/facturx-go/actions/workflows/ci.yml/badge.svg)](https://github.com/tahayassine/facturx-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/tahayassine/facturx-go.svg)](https://pkg.go.dev/github.com/tahayassine/facturx-go)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go)](https://go.dev/)
[![Go Report Card](https://goreportcard.com/badge/github.com/tahayassine/facturx-go)](https://goreportcard.com/report/github.com/tahayassine/facturx-go)
[![codecov](https://codecov.io/gh/tahayassine/facturx-go/graph/badge.svg)](https://codecov.io/gh/tahayassine/facturx-go)

`facturx-go` is the first Go-native library for the French electronic
invoicing reform (mandatory between September 2026 and September 2027).

It provides everything needed to **generate, parse, validate and convert**
electronic invoices in the formats prescribed by the regulation:

- **Factur-X** — the official French/German hybrid PDF/A-3 + XML standard
- **CII** — Cross-Industry Invoice XML (UN/CEFACT D16B)
- **UBL 2.1** — Universal Business Language XML (OASIS)
- **JSON** — direct serialisation of the canonical EN 16931 model

## Why this library?

The French e-invoicing reform forces every business to issue and receive
structured invoices. Existing tools are either heavy ERPs, locked SaaS
platforms, or written in PHP/Java. There was **no native Go option**.

`facturx-go` fills that gap:

- **Zero runtime dependencies** beyond `golang.org/x/text` (encoding helpers)
- **170+ EN 16931 business rules** (BR-*, BR-CO-*, BR-FR-*) implemented in
  pure Go, runnable from any context (lib, CLI, Lambda, CI hook)
- **Five Factur-X profiles** (`MINIMUM`, `BASIC WL`, `BASIC`, `EN 16931`,
  `EXTENDED`) with proper `/AF` (Associated Files) embedding and XMP
  metadata, including the PDF/A extension schema for the `fx:` namespace
- **Strict monetary representation** — integer cents (`int64`), basis points
  for VAT rates (`int`), never `float64`
- **Round-trip correctness** — every `Encode(Decode(x))` produces a
  semantically equivalent document, exhaustively tested
- **Stable API** designed for libraries to build on top

## Installation

```bash
go get github.com/tahayassine/facturx-go
```

Or install the CLI binary:

```bash
go install github.com/tahayassine/facturx-go/cmd/cli@latest
# binary will be in $(go env GOPATH)/bin (you may want to rename to facturx)
```

## Quick start

### Validate an invoice

```go
package main

import (
    "fmt"
    "os"

    "github.com/tahayassine/facturx-go/pkg/convert"
    "github.com/tahayassine/facturx-go/pkg/en16931"
)

func main() {
    data, _ := os.ReadFile("invoice.pdf")  // or .xml — auto-detected

    format, ok := convert.Detect(data)
    if !ok {
        fmt.Println("unknown format")
        return
    }

    inv, err := convert.Decode(data, format)
    if err != nil {
        fmt.Printf("parse error: %v\n", err)
        return
    }

    result := en16931.Validate(inv)
    if result.Valid {
        fmt.Printf("OK — %s, %d lines, %d cents TTC\n",
            inv.Number, len(inv.Lines), inv.Totals.TaxInclusiveAmount)
    } else {
        for _, e := range result.Errors {
            fmt.Printf("[%s] %s: %s\n", e.Rule, e.Field, e.Message)
        }
    }
}
```

### Generate a Factur-X PDF

```go
package main

import (
    "log"
    "os"
    "time"

    "github.com/tahayassine/facturx-go/pkg/en16931"
    "github.com/tahayassine/facturx-go/pkg/facturx"
)

func main() {
    inv := &en16931.Invoice{
        Number:       "FC-2026-0001",
        IssueDate:    time.Now().UTC(),
        TypeCode:     en16931.TypeCommercialInvoice,
        CurrencyCode: en16931.EUR,
        ProcessControl: en16931.ProcessControl{
            SpecificationIdentifier: "urn:cen.eu:en16931:2017",
        },
        Seller: en16931.Party{
            Name:                "Acme SAS",
            LegalRegistrationID: "12345678901234",
            VATIdentifier:       "FR32123456789",
            Address: en16931.PostalAddress{
                City: "Paris", PostCode: "75001",
                CountryCode: en16931.CountryFR,
            },
        },
        Buyer: en16931.Party{
            Name: "Customer SARL",
            Address: en16931.PostalAddress{
                City: "Lyon", PostCode: "69001",
                CountryCode: en16931.CountryFR,
            },
        },
        Lines: []en16931.InvoiceLine{{
            ID: "1", Quantity: "1", UnitCode: en16931.UnitPiece,
            NetAmount: 50000, // 500.00 EUR (cents)
            Price:     en16931.PriceDetails{NetPrice: 50000},
            Tax: en16931.LineTax{
                CategoryCode: en16931.TaxStandardRate,
                Rate:         en16931.FRVATNormal, // 2000 = 20.00 %
            },
            Item: en16931.ItemInfo{Name: "Consulting"},
        }},
        TaxBreakdown: []en16931.TaxBreakdown{{
            TaxableAmount: 50000, TaxAmount: 10000,
            CategoryCode: en16931.TaxStandardRate,
            Rate:         en16931.FRVATNormal,
        }},
        Totals: en16931.DocumentTotals{
            LineTotalAmount:    50000,
            TaxExclusiveAmount: 50000,
            TaxAmount:          10000,
            TaxInclusiveAmount: 60000,
            DueAmount:          60000,
        },
    }

    pdf, err := facturx.Generate(inv, facturx.GenerateOptions{
        Profile: facturx.ProfileEN16931,
    })
    if err != nil {
        log.Fatal(err)
    }
    os.WriteFile("invoice.pdf", pdf, 0644)
}
```

### CLI

```bash
# Build
go build -o bin/facturx ./cmd/cli

# Generate a sample invoice
./bin/facturx generate --output=facture.pdf

# Validate any input format (auto-detected)
./bin/facturx validate facture.pdf
./bin/facturx validate facture-cii.xml
./bin/facturx validate facture-ubl.xml

# Convert between formats
./bin/facturx convert --from=cii --to=ubl invoice.xml > invoice-ubl.xml
./bin/facturx convert --from=ubl --to=facturx invoice.xml > invoice.pdf

# Inspect contents (JSON dump)
./bin/facturx inspect facture.pdf
```

## Packages

| Import path | Purpose |
|-------------|---------|
| [`pkg/en16931`](./pkg/en16931) | Canonical semantic model + 170+ business rule validators |
| [`pkg/cii`](./pkg/cii) | Cross-Industry Invoice XML marshal/unmarshal |
| [`pkg/ubl`](./pkg/ubl) | UBL 2.1 XML marshal/unmarshal |
| [`pkg/facturx`](./pkg/facturx) | Factur-X PDF/A-3 generation with embedded XML and XMP |
| [`pkg/convert`](./pkg/convert) | Format conversion via the canonical EN 16931 model |

The model `en16931.Invoice` acts as the canonical pivot — any format can be
decoded to it and any format can be encoded from it, so all conversions are
expressed as `format A → en16931.Invoice → format B`.

## Supported invoice types (UNTDID 1001)

| Code | Type |
|------|------|
| `380` | Commercial invoice |
| `381` | Credit note |
| `383` | Debit note |
| `384` | Corrected invoice |
| `386` | Prepayment invoice |
| `389` | Self-billed invoice |
| `261` | Self-billed credit note |
| `751` | Invoice information for accounting purposes |

## Validation rules

All 170+ EN 16931 business rules are implemented in
[`pkg/en16931/validate.go`](./pkg/en16931/validate.go), grouped by category:

- **Document level** — BR-1 to BR-16 (mandatory fields, document totals consistency)
- **Parties** — BR-6 / BR-7 / BR-CO-26 / BR-62..64 (seller and buyer identifiers)
- **Lines** — BR-21 to BR-28, BR-CO-04 (line-level coherence)
- **VAT categories** — BR-S-* / BR-Z-* / BR-E-* / BR-AE-* / BR-G-* / BR-K-* / BR-O-*
- **Payment** — BR-49 to BR-61 (payment means, IBAN, SEPA mandate)
- **Allowances and charges** — BR-31 to BR-38, BR-41, BR-43
- **France-specific** — BR-FR-* (SIREN/SIRET requirement, French VAT rates)

Every rule has a dedicated test in
[`pkg/en16931/validate_test.go`](./pkg/en16931/validate_test.go).

## Project layout

```
facturx-go/
├── pkg/
│   ├── en16931/             # canonical model + validation
│   ├── cii/                 # Cross-Industry Invoice XML
│   ├── ubl/                 # UBL 2.1 XML
│   ├── facturx/             # Factur-X PDF/A-3 + XMP
│   └── convert/             # format conversion
├── cmd/cli/                 # CLI binary
├── docs/                    # additional documentation
└── .github/                 # CI workflows and templates
```

## Status

| Aspect | Status |
|--------|:---:|
| Canonical EN 16931 model | ✅ |
| 170+ validation rules | ✅ |
| CII XML encode/decode + round-trip tested | ✅ |
| UBL 2.1 XML encode/decode | ✅ |
| Factur-X PDF generation (5 profiles) | ✅ |
| `/AF` Associated Files embedding | ✅ |
| XMP metadata + PDF/A extension schema | ✅ |
| **Strict PDF/A-3b (font embedding, output intent)** | 🚧 in progress |
| **Validation against the official CEN Schematron** | 🚧 planned |
| **v0.1.0 release on pkg.go.dev** | 🚧 planned |

API stability: while the version starts with `0.`, the API is considered
**unstable** — breaking changes can land between minors. From `1.0.0`
onwards we commit to semantic versioning guarantees.

## Contributing

Pull requests are welcome. Read [CONTRIBUTING.md](./CONTRIBUTING.md) for the
workflow, the code conventions and how to add new validation rules or formats.

All contributors are expected to follow the [Code of Conduct](./CODE_OF_CONDUCT.md).

Security vulnerabilities must be reported privately according to
[SECURITY.md](./SECURITY.md).

## License

[MIT](./LICENSE) — Copyright © 2026 Taha Yassine and facturx-go contributors.

---

🇫🇷 Built for the French e-invoicing reform · EN 16931 compliant · Made with Go
