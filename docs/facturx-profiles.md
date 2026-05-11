# Factur-X Profiles

Factur-X defines five conformance profiles, ordered from least data
(MINIMUM) to most data (EXTENDED). Each profile specifies which EN 16931
Business Terms must be present.

## Profile Overview

| Profile | Constant | Data Level | Use Case |
|---------|----------|------------|----------|
| MINIMUM | `ProfileMinimum` | Invoice metadata only | Archival, basic bookkeeping |
| BASIC WL | `ProfileBasicWL` | + Line totals | Summary invoices without line details |
| BASIC | `ProfileBasic` | + Line items | Standard business invoices |
| EN 16931 | `ProfileEN16931` | Full EN 16931 | EU-compliant invoices |
| EXTENDED | `ProfileExtended` | + Extra fields | Complex B2B scenarios |

## Profile URNs

Each profile maps to a specific URN written into the XMP metadata of the
Factur-X PDF and into the CII XML header:

| Profile | URN |
|---------|-----|
| MINIMUM | `urn:factur-x.eu:1p0:minimum` |
| BASIC WL | `urn:factur-x.eu:1p0:basicwl` |
| BASIC | `urn:cen.eu:en16931:2017#compliant#urn:factur-x.eu:1p0:basic` |
| EN 16931 | `urn:cen.eu:en16931:2017` |
| EXTENDED | `urn:cen.eu:en16931:2017#conformant#urn:factur-x.eu:1p0:extended` |

## Usage

```go
opts := facturx.GenerateOptions{
    Profile:  facturx.ProfileEN16931,
    Language: "fr",
}
pdf, err := facturx.Generate(inv, opts)
```

Use `ProfileFromURN(urn)` to resolve a URN string back to a `Profile` value.
