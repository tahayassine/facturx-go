# Changelog

All notable changes to `facturx-go` are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Coming next
- Strict PDF/A-3b conformance (font embedding, sRGB output intent)
- Validation against the official CEN Schematron
- v0.1.0 publication on pkg.go.dev

## [0.1.0] - 2026-05-08

### Added
- Canonical EN 16931 invoice model (`pkg/en16931`) with all BT-* / BG-* fields.
- 170+ business rule validators (BR-*, BR-CO-*, BR-FR-*).
- Cross-Industry Invoice XML marshal / unmarshal (`pkg/cii`) with round-trip
  testing and proper `rsm:` / `ram:` / `udt:` namespace prefixing.
- UBL 2.1 XML marshal / unmarshal (`pkg/ubl`).
- Factur-X PDF generation (`pkg/facturx`) with:
  - Five profiles (`MINIMUM`, `BASIC WL`, `BASIC`, `EN 16931`, `EXTENDED`).
  - CII XML embedded via `/AF` (PDF 2.0 Associated Files).
  - XMP metadata declaring PDF/A-3 + Factur-X conformance.
  - PDF/A extension schema for the `fx:` namespace.
  - `/Names /EmbeddedFiles` legacy fallback for older PDF readers.
  - `/MarkInfo` and `/Lang` accessibility hints.
- Format conversion (`pkg/convert`) via the canonical model, with auto
  format detection.
- CLI binary (`cmd/cli`) exposing `validate`, `convert`, `generate`,
  `inspect`, `version`.
- 50+ tests covering rule violations, round-trip integrity, embedded XML
  extraction and PDF visual structure.

[Unreleased]: https://github.com/tahayassine/facturx-go/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/tahayassine/facturx-go/releases/tag/v0.1.0
