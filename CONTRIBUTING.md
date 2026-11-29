# Contributing

go-semver-audit does not accept pull requests. Pull requests from outside the project will be closed without review.

Bug reports and feature requests are welcome as [issues](https://github.com/devblac/go-semver-audit/issues). Please search the existing issues first.

## Reporting a bug

A useful report includes:

- The command you ran, with all flags
- What you expected to happen and what happened instead, including the full output
- The output of `go-semver-audit -version`, `go version` and `go env GOOS GOARCH`
- The module and the two versions involved, if they are public, or a minimal module that reproduces the problem

False positives (a change reported that does not break your code) and false negatives (a break that was not reported) are both bugs. For a false negative, the compile error from `go build` with the new version helps a lot.

## Requesting a feature

Describe the problem you are trying to solve and how you would expect the tool to behave. Examples from real upgrades are more useful than a proposed implementation.

## Code of Conduct

Participation in issues is subject to the [Code of Conduct](CODE_OF_CONDUCT.md).
