# Contributing to facturx-go

Thank you for your interest in `facturx-go`! This project aims to be the
reference Go library for French electronic invoicing. Contributions are
warmly welcome.

> 💡 **Language policy.** Code, comments, commit messages and technical
> documentation are written in **English**. Discussions and issues can be in
> French or English.

## Table of contents

- [Code of conduct](#code-of-conduct)
- [Getting started](#getting-started)
- [How to contribute](#how-to-contribute)
- [Pull request rules](#pull-request-rules)
- [Code conventions](#code-conventions)
- [Running the tests](#running-the-tests)
- [Repository layout](#repository-layout)
- [Adding a validation rule](#adding-a-validation-rule)
- [Adding a new format](#adding-a-new-format)
- [Reporting bugs and security issues](#reporting-bugs-and-security-issues)

## Code of conduct

This project adheres to the [Contributor Covenant](./CODE_OF_CONDUCT.md). By
participating, you agree to uphold its terms.

## Getting started

### Prerequisites

- **Go 1.25+** (`go version`)
- **Git**

### Clone and build

```bash
git clone https://github.com/tahayassine/facturx-go.git
cd facturx-go
go mod download
make test
make build
```

The build produces `bin/facturx` (the CLI). The library has zero runtime
dependencies beyond `golang.org/x/text`.

## How to contribute

In rough increasing order of effort:

1. **Report a bug** or suggest a feature using the [issue templates](https://github.com/tahayassine/facturx-go/issues/new/choose).
2. **Improve the documentation** — often the best way to start.
3. **Add a test** for a missing BR-* rule or an edge case not yet covered.
4. **Implement an open feature** — look for `good first issue` and `help wanted` labels.
5. **Review** open pull requests.

### The standard workflow

1. **Fork** the repository on your GitHub account.
2. **Clone** your fork locally.
3. Create a descriptive branch: `git checkout -b fix/br-21-line-id-validation`.
4. Make small, atomic commits.
5. Run `make test` and `make build` to make sure everything passes.
6. Push your branch: `git push origin fix/br-21-line-id-validation`.
7. Open a pull request and fill in the template.

## Pull request rules

### Commit message format

We follow [Conventional Commits](https://www.conventionalcommits.org/):

```
type(scope): short description in imperative mood

Optional longer description focused on the why, not the what.
```

Accepted types: `feat`, `fix`, `refactor`, `docs`, `test`, `chore`, `perf`,
`build`, `ci`.

Examples:

```
feat(facturx): support EXTENDED profile in PDF generation
fix(en16931): allow blank seller VAT for foreign companies
docs(readme): add quickstart for the CLI
test(cii): cover edge case where buyer has no VAT identifier
```

### PR checklist

Before requesting a review, make sure:

- [ ] The code compiles: `go build ./...`
- [ ] Tests pass: `make test`
- [ ] New public functions have at least one test
- [ ] Code is formatted: `gofmt -w .`
- [ ] Lint passes: `golangci-lint run ./...` (if installed)
- [ ] The PR description explains **the why**, not just the what
- [ ] If the PR changes a public behaviour (API, CLI, output format), an
      entry is added to [CHANGELOG.md](./CHANGELOG.md) under `## [Unreleased]`

### PR sizes

- Prefer **several small PRs** over one large PR.
- A PR under 400 lines of diff is typically reviewable in under 15 minutes.
- If a PR exceeds 800 lines, please explain why it could not be split.

## Code conventions

### Go

- **Style**: strict `gofmt`. The linter (`golangci-lint`) is the arbiter.
- **Comments**: by default **no comments**. Add one only when the **why** is
  not obvious from the code (a hidden constraint, a subtle invariant, a
  workaround for a specific bug, behaviour that would surprise a reader).
- **No narrative docstrings** on public functions unless the choice is
  non-obvious. The function name and signature should carry the meaning.
- **Errors**: return them, wrap them with `fmt.Errorf("ctx: %w", err)`. No
  `panic` in application code.
- **Testing**: colocated as `*_test.go`, package `pkg_test` when testing the
  public API.
- **Domain conventions**:
  - **Money**: integer cents (`int64`). Never `float64`.
  - **VAT rates**: basis points (`int`). 2000 = 20.00 %, 550 = 5.50 %.
  - **Dates**: `time.Time` UTC for semantic values, ISO 8601 for serialisation.
- **Imports**: stdlib → third-party → `github.com/tahayassine/facturx-go/...`,
  separated by a blank line. `goimports` enforces this.

## Running the tests

```bash
# All Go tests
make test

# Tests for a single package
go test -v ./pkg/en16931/

# A specific test
go test -v ./pkg/en16931/ -run TestBR12

# PDF visual structure and content tests
make test-visual

# Generate sample PDFs to /tmp/facturx-visual/ for human review
make visual
```

## Repository layout

```
facturx-go/
├── pkg/
│   ├── en16931/        # canonical model + 170+ BR-* rules
│   ├── cii/            # Cross-Industry Invoice XML
│   ├── ubl/            # UBL 2.1 XML
│   ├── facturx/        # Factur-X PDF/A-3 + XMP metadata
│   └── convert/        # format conversion
├── cmd/cli/            # CLI binary (validate / convert / generate / inspect)
├── docs/               # additional documentation
└── .github/            # CI workflows and issue/PR templates
```

## Adding a validation rule

1. Open `pkg/en16931/validate.go`. Find the closest matching function
   (`validateTotals`, `validateLines`, `validateFrenchRules`, ...).
2. Add the check inline, usually 3 to 6 lines.
3. Use `r.addError("BR-XX", "Field.Path", "human message with BT-X reference")`.
4. Add a test in `pkg/en16931/validate_test.go`:
   ```go
   func TestBRXX_DescriptiveName(t *testing.T) {
       inv := validInvoice()
       // mutate inv to violate the rule
       result := en16931.Validate(inv)
       assertHasError(t, result, "BR-XX")
   }
   ```
5. France-specific rules go in `validateFrenchRules` with the prefix `BR-FR-`.

## Adding a new format

1. Create `pkg/<format>/types.go` with the XML/JSON struct definitions.
2. Add `pkg/<format>/marshal.go` (`Encode(*en16931.Invoice) ([]byte, error)`)
   and `pkg/<format>/unmarshal.go` (`Decode([]byte) (*en16931.Invoice, error)`).
3. Add a round-trip test that goes Encode → Decode → compare.
4. Wire the format into `pkg/convert/convert.go` (`Decode` and `Encode`
   switches) and `pkg/convert/detect.go` (auto-detection).
5. Update the CLI usage and the README.

## Reporting bugs and security issues

### Functional bugs

Open an issue with the "Bug report" template and include:

- The library or CLI version
- OS and Go version
- Reproduction steps
- Expected versus observed behaviour
- If possible, a minimal sample file that triggers the bug

### Security vulnerabilities

**Do not open a public issue.** Follow the procedure in [SECURITY.md](./SECURITY.md).

---

Thank you for contributing! 🇫🇷
