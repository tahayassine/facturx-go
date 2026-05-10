# FAQ

## Why int64 cents instead of float64?

IEEE 754 floating point cannot represent all decimal values exactly.
`0.1 + 0.2 != 0.3` in float64. For financial software, this is
unacceptable. Using `int64` cents (1 EUR = 100 cents) guarantees exact
arithmetic. The helpers `FormatCents` and `ParseCents` convert between
decimal strings and cents without intermediate floats.

## Is this library PDF/A-3b strictly compliant?

Not yet. The current implementation embeds the CII XML correctly and
generates valid XMP metadata, making it compatible with all Factur-X
parsers. Strict PDF/A-3b conformance (embedded fonts, ICC output intent,
structure tree) is planned for v0.3.0.

## Does this work with ZUGFeRD?

ZUGFeRD (German equivalent) uses the same CII XML format and the same
profile URNs as Factur-X. The library can already encode and decode
ZUGFeRD invoices via the CII package. Full ZUGFeRD profile URN recognition
and `zugferd.xml` filename support is planned for v1.0.0.

## How does this compare to other libraries?

| | facturx-go | factur-x (Python) | Mustang (Java) |
|---|---|---|---|
| Language | Go | Python | Java |
| Dependencies | 1 (`golang.org/x/text`) | Several (lxml, etc.) | Several |
| Binary size | ~8 MB (static) | Requires Python runtime | Requires JVM |
| Startup time | ~5ms | ~500ms | ~1s+ |
| Validation | 170+ pure Go rules | Limited | Full Schematron |

## Can I use this in a web service?

Yes. The library is stateless and safe for concurrent use. Import the
packages directly and call `Validate`, `Encode`, `Decode`, or `Generate`
from your HTTP handlers. All functions accept and return `[]byte` or
structs — no file I/O required.

## What Go version is required?

Go 1.24 or later. The module follows standard Go module versioning.

## How do I report a security vulnerability?

Email `dev@tahayassine.com` with details. Do not open a public issue.
See [SECURITY.md](../SECURITY.md) for the full policy and response
timelines.
