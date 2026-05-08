# Security policy

## Supported versions

`facturx-go` is in pre-1.0 development. During this phase, only the latest
released minor version receives security updates.

| Version | Supported |
|---------|:---------:|
| 0.1.x   | ✅         |
| < 0.1   | ❌         |

From `1.0.0` onwards, the two most recent minor versions will be supported
for 12 months.

## Reporting a vulnerability

**Do not open a public issue** to report a security flaw.

### Procedure

Send an email to **dev@tahayassine.com** with:

- **Subject**: `[SECURITY] facturx-go - <short description>`
- A detailed **description** of the issue
- **Steps** to reproduce
- The estimated **impact** (read, write, auth bypass, denial of service, ...)
- The affected **version** (commit SHA if a local build)
- Your **contact details** for follow-up (you will be credited in the
  changelog if you wish)

### Response timeline

| Phase | Target |
|-------|--------|
| Acknowledgement | < 48 hours |
| Initial assessment (severity, scope) | < 7 days |
| Fix and coordinated disclosure | 30 to 90 days depending on severity |

For **critical** issues (RCE, data exfiltration, auth bypass), we aim for a
fix within 7 days.

### Our commitments

- You will receive regular updates on the progress.
- Once the fix is shipped, you will be credited (with your consent) in the
  release notes and the changelog.
- No legal action will be taken against researchers who:
  - report vulnerabilities in good faith,
  - do not exfiltrate or modify any user data,
  - do not affect the availability of any production service running this code.

## Scope

### In scope

- Code under `pkg/`, `cmd/cli/` of this repository.
- Official binaries published as GitHub releases under
  `tahayassine/facturx-go`.

### Out of scope

- Third-party dependencies (please report those to their maintainers).
- Self-hosted deployments modified by third parties.
- Attacks requiring physical access to the victim's machine.
- Brute force on endpoints exposed by integrators (please report as a bug,
  not as a vulnerability).

## Specific concerns

`facturx-go` parses XML and PDF files supplied by external parties. We pay
particular attention to:

- **XXE / XML External Entity** injection via `DOCTYPE` or external parameters.
- **Billion laughs / quadratic blowup** — XML amplification attacks.
- **Path traversal** in any file-handling helper.
- **DoS through malformed files** — memory or CPU explosion on read.
- **Injection** in PDF generation (special PDF characters not escaped).
- **Validation bypass** — making a non-conforming document pass as valid.
- **Information leaks** in logs or error messages.

## Best practices for contributors

If you write code that parses external input:

- Always bound payload size before parsing.
- Always set a context timeout when reading data.
- For XML: use the standard `encoding/xml` parser (external entities are
  disabled by default). **Never** enable a custom entity resolver without a
  security review.
- Escape user-supplied strings before writing them into a PDF
  (`encodePDFString` in `pkg/facturx/pdfwriter.go`).
- Never log the full content of user payloads — only metadata (size, format,
  duration).

Thank you for helping keep `facturx-go` safe.
