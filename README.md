# go-semver-audit

[![CI](https://github.com/devblac/go-semver-audit/actions/workflows/ci.yml/badge.svg)](https://github.com/devblac/go-semver-audit/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/devblac/go-semver-audit/branch/main/graph/badge.svg)](https://codecov.io/gh/devblac/go-semver-audit)
[![Go Reference](https://pkg.go.dev/badge/github.com/devblac/go-semver-audit.svg)](https://pkg.go.dev/github.com/devblac/go-semver-audit)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

go-semver-audit reports the breaking changes in a Go dependency upgrade that affect your code. It compares the exported API of the version you use with the version you are upgrading to, and lists only the changes your code depends on, with the file and line of each use.

A failing build after a dependency bump tells you that something broke. This tool tells you what changed upstream and where your code is affected, before or after you upgrade. It is most useful for `v0.x` modules, multi-version jumps, and Dependabot or Renovate pull requests.

## Installation

```bash
go install github.com/devblac/go-semver-audit/cmd/go-semver-audit@latest
```

Go 1.26 or later is required.

## Usage

Run it from the root of your module and pass the upgrade as `module@version`:

```bash
go-semver-audit -upgrade github.com/gin-gonic/gin@v1.9.0
```

To analyze a module in another directory:

```bash
go-semver-audit -path ./myproject -upgrade github.com/pkg/errors@v0.9.1
```

The version can be any version query the go command accepts, such as `latest`.

### Example

A minor release, `v1.4.0` to `v1.5.0`, removed a function, added a `context.Context` parameter to a method, and added a method to an interface the project implements in a test:

```
$ go-semver-audit -upgrade example.com/kvstore@v1.5.0 -v
Analyzing upgrade: example.com/kvstore v1.4.0 -> v1.5.0

⚠️  BREAKING CHANGES DETECTED

Summary: 3 breaking change(s) affecting 4 location(s).

What to fix next:
  - Remove/replace kvstore.OpenWithOptions (function) at main.go:11
  - Update call to kvstore.Store.Get at cache/cache.go:10, and 1 more
  - Update implementations of kvstore.Iterator at cache/cache_test.go:15

Removed Symbols:
  - kvstore.OpenWithOptions (function) (used in: main.go:11)

Changed Signatures:
  - kvstore.Store.Get
    Old: func(key string) ([]byte, error)
    New: func(ctx context.Context, key string) ([]byte, error)
    Used in: cache/cache.go:10, main.go:17

Modified Interfaces:
  - kvstore.Iterator
    Added methods:
      - Err() error
    Used in: cache/cache_test.go:15

Summary: 3 breaking change(s) affecting 4 location(s) in your code.
```

### Output formats

The default output is plain text. `-json` produces machine-readable output for CI, `-markdown` produces a report suited to pull request comments, and `-html` produces a standalone page:

```bash
go-semver-audit -upgrade github.com/stretchr/testify@v1.8.0 -json
go-semver-audit -upgrade github.com/gorilla/mux@v1.8.0 -html > audit.html
```

### Auditing every available update

`-all` finds the direct dependencies that have a newer version within their current major version (as reported by `go list -m -u all`) and analyzes each of them in one run:

```bash
go-semver-audit -all
```

The project is loaded once and shared across modules, and a failure on one module does not stop the others. The report lists the result for each module, followed by the upgrades that could not be analyzed and the dependencies that are required but not imported by any package. With `-json`, the output is an object with `breaking`, `results`, `errors` and `not_imported` fields, where each entry in `results` has the same shape as the output of `-upgrade -json`.

Indirect dependencies, modules with a `replace` directive and new major versions are not included.

### Major version upgrades

A new major version has a new module path, such as `example.com/lib/v2` or `gopkg.in/yaml.v3`. Pass the new path; the version currently required is found by matching the path without its major version suffix:

```bash
# the project requires example.com/lib v1.4.0
go-semver-audit -upgrade example.com/lib/v2@v2.0.0
```

Each imported package is compared with the package at the same path in the new module (`example.com/lib/sub` with `example.com/lib/v2/sub`). The change of module path is not itself reported: `func New() *lib.Config` is unchanged even though `Config` now lives in `example.com/lib/v2`. The report header shows both paths, and JSON output includes `old_module`.

### Compile check

The API comparison does not catch every kind of break (see [Limitations](#limitations)). With `-verify`, the project is also type-checked against the new version, including test files, and any compile errors are reported alongside the API changes:

```
$ go-semver-audit -upgrade example.com/geo@v1.1.0 -verify
Analyzing upgrade: example.com/geo v1.0.0 -> v1.1.0

⚠️  BREAKING CHANGES DETECTED

Compile errors with the new version (1):
  - main.go:6:21: too few values in struct literal of type geo.Point
  The API diff found no breaking change that explains these errors.
```

The upgrade is applied with `go get` to temporary copies of `go.mod` and `go.sum`, passed to the go command with `-modfile`, so the dependency's own requirements are raised as in a real upgrade and your files are never modified. The check is optional because it type-checks the whole project a second time. `-verify` is not available with `-all` or for major version upgrades.

## GitHub Action

The action runs on pull requests that change `go.mod`, such as those opened by Dependabot or Renovate. It analyzes each direct dependency the pull request upgrades and posts the result as a comment, which is updated in place on later pushes.

```yaml
# .github/workflows/semver-audit.yml
name: Dependency audit

on:
  pull_request:
    paths: ["**/go.mod"]

permissions:
  contents: read
  pull-requests: write # to post the comment

jobs:
  go-semver-audit:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: stable
      - uses: devblac/go-semver-audit@main # pin a release tag or commit SHA
```

Upgrades are found by comparing the `go.mod` of the base and head commits, and each one is analyzed against the base commit, which is the code the upgrade will be applied to. Indirect dependencies are skipped. A major version bump that replaces `example.com/lib` with `example.com/lib/v2` is analyzed as an upgrade; if the old major version is still required, the new one is treated as a new dependency and skipped.

| Input | Description | Default |
|-------|-------------|---------|
| `working-directory` | Directory containing the `go.mod` to audit, relative to the repository root | `.` |
| `comment` | Post the report as a pull request comment | `true` |
| `fail-on-breaking` | Fail the step when an upgrade breaks code in this project | `true` |
| `fail-on-error` | Fail the step when an upgrade could not be analyzed | `false` |
| `github-token` | Token used to post the comment | `${{ github.token }}` |

Outputs are `breaking` (`"true"` or `"false"`), `upgrades` (the number of upgrades analyzed) and `report` (the path to the Markdown report). The report is also written to the job summary, so it is available when the token cannot post comments, for example on pull requests from forks.

In a repository with several modules, add one step per module with a different `working-directory`. Each module keeps its own comment.

## Flags

| Flag | Description | Default |
|------|-------------|---------|
| `-upgrade` | Upgrade to analyze, as `module@version`. `module` may be a new major version path | required unless `-all` or `-list-upgrades` is set |
| `-path` | Path to the Go module to analyze | `.` |
| `-all` | Analyze every direct dependency with a newer version in its major version | `false` |
| `-verify` | Also type-check the project against the new version | `false` |
| `-json` | JSON output | `false` |
| `-markdown` | GitHub-flavored Markdown output | `false` |
| `-html` | HTML output | `false` |
| `-list-upgrades` | Print `module@version` for each direct dependency whose version differs between the project's `go.mod` and the given one, then exit | |
| `-v` | Verbose output | `false` |
| `-version` | Print the version and exit | |

`-strict` and `-unused` are deprecated and have no effect. They are still accepted so that existing scripts keep working.

### Exit codes

| Code | Meaning |
|------|---------|
| `0` | No breaking changes |
| `1` | Breaking changes found, or, with `-verify`, the project does not compile against the new version |
| `2` | The analysis could not be completed |

With `-all`, the exit code is `1` if any upgrade breaks the project, otherwise `2` if any upgrade could not be analyzed, otherwise `0`. A breaking change takes precedence, so a failure on one module never hides a break in another. Dependencies that the project does not import do not affect the exit code.

## How it works

1. The project, including test files, is loaded and type-checked with `golang.org/x/tools/go/packages`, and the current version of the dependency is read from the build list.
2. Both versions of the dependency are downloaded with `go mod download` into the module cache.
3. The packages of the dependency that the project imports are type-checked in both versions, and their exported functions, methods, types, interfaces, variables, constants and struct fields are collected.
4. Each use of the dependency in the project is recorded by package, receiver type and symbol.
5. The two versions are compared, and only the changes to symbols the project uses are reported. An added interface method is reported where the project implements the interface, and a removed one where the project calls it.
6. With `-verify`, the upgrade is applied to temporary copies of `go.mod` and `go.sum`, and the project is type-checked again.

Dependency code is downloaded and type-checked. It is never executed.

## Limitations

go-semver-audit compares API signatures. It does not detect changes in behavior when a signature stays the same.

The API comparison does not cover constant values, changes between pointer and value receivers, struct fields added to a type that the project builds with unkeyed composite literals (`lib.Point{1, 2}`), fields promoted from an unexported embedded type, or changes in other modules that the upgrade pulls in. Except for constant values, these are reported as compile errors by `-verify`.

Other known limitations:

- A package that was moved or renamed in a new major version is reported as removed. If the project already requires two major versions of a module, an upgrade to a third is refused rather than guessed.
- Renaming a type parameter of a generic function is reported as a signature change.
- A project type that implements a library interface is counted as an implementation even if it is never used as that interface.
- Uses through reflection are not detected.
- Only the build constraints of the current platform are analyzed.
- Vendored dependencies and modules that use cgo may not be fully analyzed.
- `-verify` runs with `GOWORK=off`, so a project that only builds inside a `go.work` workspace reports errors that the upgrade did not cause.
- `-all` skips modules with a `replace` directive, and needs a module proxy (or `GOPROXY=direct`) to find newer versions.

The report is an aid for reviewing an upgrade, not a substitute for running your tests.

## Troubleshooting

`module ... not found in project dependencies`: no package in the module imports the dependency, including tests. It may be an indirect dependency, or imported only under build tags that are not active on the current platform.

`packages contain errors`: the project, including its tests, must compile with its current dependency versions. Check with `go vet ./...`.

`compile check failed: go get ...`: with `-verify`, `go get module@version` could not apply the upgrade, for example because the version does not exist or conflicts with another requirement. The message comes from the go command; your `go.mod` was not changed.

The first run is slow: both versions of the dependency and their own dependencies are downloaded and type-checked. Later runs reuse the module and build caches.

## Development

```bash
go test ./...          # all tests, including the end-to-end tests
go test -short ./...   # unit tests only
make check             # format, lint and test
```

The end-to-end tests serve module versions from a local file-based `GOPROXY` and need no network access. CI runs the tests on Linux, macOS and Windows with Go 1.26 and 1.27, along with `go vet`, `gofmt` and `staticcheck`. See [TESTING.md](TESTING.md) for details.

Pushing a `v*` tag builds release binaries with GoReleaser and publishes a GitHub release.

## Related tools

- [gorelease](https://pkg.go.dev/golang.org/x/exp/cmd/gorelease) checks a module you publish for incompatible changes before you tag a release. go-semver-audit works from the consumer side.
- [apidiff](https://pkg.go.dev/golang.org/x/exp/apidiff) is a library for computing the API differences between two versions of a package.
- [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck) reports known vulnerabilities that affect your code.

## Contributing

This project does not accept pull requests. Bug reports and feature requests are welcome as [issues](https://github.com/devblac/go-semver-audit/issues). See [CONTRIBUTING.md](CONTRIBUTING.md) for what to include in a report.

## License

MIT. See [LICENSE](LICENSE).
