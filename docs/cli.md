# CLI Reference

The `facturx` CLI provides command-line access to all library features.

## Installation

```bash
go install github.com/tahayassine/facturx-go/cmd/cli@latest
```

Or build from source:

```bash
make build
# Binary: bin/facturx
```

## Commands

### validate

Validate an invoice file against EN 16931 business rules.

```bash
facturx validate invoice.xml
facturx validate invoice.pdf
facturx validate --format=ubl invoice.xml
```

**Flags:**
- `--format=FORMAT` — Force format (`cii`, `ubl`, `facturx`). Auto-detected if omitted.

**Exit codes:**
- `0` — Invoice is valid
- `1` — Validation errors found or file unreadable

### convert

Convert an invoice between formats.

```bash
facturx convert --from=cii --to=ubl invoice.xml > invoice-ubl.xml
facturx convert --from=cii --to=facturx invoice.xml > invoice.pdf
```

**Flags:**
- `--from=FORMAT` — Source format (required)
- `--to=FORMAT` — Target format (required)

### generate

Generate a sample Factur-X PDF invoice.

```bash
facturx generate
facturx generate --output=my-invoice.pdf
```

**Flags:**
- `--output=FILE` — Output path (default: `facture.pdf`)

### inspect

Parse and display the full invoice structure as JSON.

```bash
facturx inspect invoice.xml
facturx inspect invoice.pdf
```

### version

Print the CLI version.

```bash
facturx version
```

## CI Integration

Use `facturx validate` in CI pipelines to reject invalid invoices:

```yaml
# GitHub Actions example
- run: facturx validate invoices/*.xml
```

```bash
# Shell script
for f in invoices/*.xml; do
  facturx validate "$f" || exit 1
done
```
