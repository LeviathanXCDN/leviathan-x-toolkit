# Contributing

Thanks for considering a contribution. Clear, reproducible reports and focused
changes help keep the project reliable and easy to review.

## Useful contributions

Bug reports should include the command, relevant input, expected behavior, and
actual output. For incorrect component or advisory results, include the
component slug, reported version, and coverage summary. Redact credentials and
private data.

## Ground rules

Only assess systems you own or have explicit permission to test. Changes that
send network requests must be documented and limited to the target the operator
provided.

Keep results honest: missing advisory data or unreadable versions must not be
presented as proof that a component is safe. Include or update focused tests
when changing behavior.

## Working on it

Use Go 1.27 or newer:

```bash
git clone https://github.com/LeviathanXCDN/leviathan-x-toolkit.git
cd leviathan-x-toolkit
go test ./... -count=1
go vet ./...
```

Please run the tests and vet before opening a pull request. If a check cannot
be run, note that in the pull request.

### Commit messages

Say what changed and why. The `why` is the part that matters six months later.
Full sentences, no bullet lists of file names.

## Security reports

Please follow [SECURITY.md](SECURITY.md) rather than reporting security issues
in a public issue.
