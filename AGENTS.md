# Agent instructions

Go library. Exported names are its public API: don't break them without a major version (https://semver.org).
These defaults apply unless the owner says otherwise.

## Code
- Follow the Google Go Style Guide (https://google.github.io/styleguide/go/) and run `gofmt`.
- Standard library first. A new dependency needs a reason.
- Never discard an error silently. Standard `testing`, table-driven tests.
- Don't hand-edit generated code.

## Checking
- `gofmt -l . && go vet ./... && go test -race ./...`, the same as CI.
- Update the README in the same change as the behaviour.

## Git
- Branch and open a PR. Semantic commits (`feat:`, `fix:`, `chore:`), with PR titles to match.
- Link the source (ticket, issue, document) in commits and PRs.
- No secrets or personal data, including commit emails.
- Pin actions to a full commit SHA with the version in a comment.
