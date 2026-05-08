<!-- Thanks for your contribution! Fill in this template to make review easier. -->

## What

<!-- 1-2 sentences: what does this PR change? -->

## Why

<!-- The context that motivated the change. Reference an issue: Closes #123 -->

## How

<!-- Non-obvious implementation choices. Skip if the PR is trivial. -->

## How to test

```bash
# Commands the reviewer can run to validate
make test
# or a specific scenario
./bin/facturx validate testdata/example.xml
```

## Checklist

- [ ] The code compiles (`go build ./...`)
- [ ] Tests pass (`make test`)
- [ ] New or modified code is covered by at least one test
- [ ] `gofmt -w .` has been run
- [ ] `golangci-lint run ./...` reports no new errors (if installed)
- [ ] CHANGELOG is updated if the PR changes a public behaviour
- [ ] Associated documentation (README, docs/) is updated if relevant

## Notes for the reviewer

<!-- Anything that deserves special attention, open questions, out-of-scope ideas... -->
