# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Deprecated
- `-unused` and `-strict` have no effect and print a warning; they are still accepted so existing scripts don't fail with "flag provided but not defined", and will be removed in a later release. Unused dependency detection compared import paths with module paths and reported dependencies that were in use; `go mod tidy` already removes unused dependencies reliably. It was the only source of warnings, so `-strict` has nothing left to act on. (Before this, `-strict` also failed on every upgrade, because it counted added symbols as warnings)

### Added
- `-verify`: an opt-in compile check. After the API diff, the upgrade is applied with `go get` to temporary copies of `go.mod` and `go.sum` (via `-modfile`, so the project's files are never written), and the project, test files included, is type-checked against it. Compile errors are reported in every format ("Compile errors with the new version"; `build_errors` in JSON), relative to the project root and once each, and make the run exit `1` like breaking changes; if the upgrade itself cannot be applied the run exits `2`. This catches breaks the API diff cannot see, such as a field added to a struct used in an unkeyed literal (`lib.Point{1, 2}`), a method moved to a pointer receiver, or a change in another module the upgrade pulls in, and the report says when the API diff found nothing that explains them. Without `-verify`, output is unchanged
- `-all`: audits every direct dependency that has a newer version within its major version, as reported by `go list -m -u all`, in one run. The project is type-checked once and shared across modules. A module that fails to analyze is reported with its error and does not stop the others; required modules that no package imports are listed separately, as there is no usage to check. Text, Markdown and HTML output start with a summary line followed by each module's usual report; JSON is `{"breaking", "results", "errors", "not_imported"}`, with the `-upgrade -json` object in `results`. Exit code `1` if any upgrade breaks the project, otherwise `2` if any could not be analyzed, otherwise `0`. Indirect and replaced modules are skipped, and output of a single `-upgrade` is unchanged
- GitHub Action (`uses: devblac/go-semver-audit@...`) that audits every direct dependency a pull request upgrades - such as a Dependabot or Renovate PR - and posts the result as a PR comment, updated in place on later pushes. Also writes a job summary, exposes `breaking`/`upgrades`/`report` outputs, and can fail the check on breaking changes. Analysis runs against the PR's base commit, where the project is known to build. In a monorepo each module (`working-directory`) keeps its own comment, and when a later push leaves no upgrades the earlier comment is updated to say so
- Interface changes are reported only where they break the project. Adding a method breaks the project's own implementations of the interface, and is reported there (`implemented_in` in JSON); removing a method breaks calls to it. Before, any change to an interface the project merely used was reported, so code that only calls through an interface - the common case - got a false positive whenever a library extended it. Types that get the interface's methods by embedding it, or a type of the library, do not count as implementations
- Exported variables, constants and struct fields are now part of the compared API, as are the underlying types of named types. Removing one, changing its type, turning a var into a const (or the reverse), or changing `type ID int` to `type ID string` is reported where your code uses it. Using a field also counts as using its struct type, as calling a method already did. Changes of this kind are labeled by kind (`var`, `const`, `field`, `type`) in every report, and carry a `type` field in JSON `changed` entries
- `-markdown` output: a GitHub-flavored Markdown report for pull request comments and job summaries, with a table of breaking changes and collapsible signature details
- `-list-upgrades <go.mod>`: prints `module@version` for each direct dependency whose version differs between the project's go.mod and the given one, e.g. the head of a Dependabot or Renovate PR. Indirect requirements are skipped. A major version path change (`example.com/lib` → `example.com/lib/v2`) is listed under the new path when the old path is dropped in the same change and no other major version of the module was dropped with it; a new major version required next to the old one is a new dependency and is not listed
- Major version upgrades: `-upgrade example.com/lib/v2@v2.0.0` (or `gopkg.in/yaml.v3@...`) is compared against the earlier major version the project requires, found by its module path without the major version suffix (via `golang.org/x/mod/module`). Each imported package is compared with the package at the same path in the new module (`example.com/lib/sub` with `example.com/lib/v2/sub`), and the module's own types inside signatures and types compare equal across the path change, so `func New() *Config` is not reported just because `Config` moved to `example.com/lib/v2`. Reports show both paths in the header (`example.com/lib v1.4.0 -> example.com/lib/v2 v2.0.0`); JSON gains `old_module`, present only when the path changes, so output for ordinary upgrades is unchanged. Entries keep the import path the project uses today as their `package`. Remaining gaps: packages moved or renamed in the new major version are reported as removed, and a project that already requires two major versions of the module gets an error instead of a guess

### Fixed
- Module versions are now fetched with `go mod download` and loaded from the module cache. Previously `packages.Load("module@version")` always failed silently, so every upgrade was reported as having no breaking changes
- Analysis fails loudly when a dependency package cannot be type-checked instead of diffing an empty API
- Packages removed in the new version are reported as removed symbols, including a module's root package that disappears while its subpackages remain
- Version queries such as `@latest` are resolved to the concrete version analyzed
- Symbols are matched by package path and receiver type instead of bare name. Methods were recorded as `Type.Method` in the API but as `Method` in usage, so **no method signature change or removal was ever detected**; same-named symbols in different packages of a module also overwrote each other (`lib.New` vs `lib/keep.New`)
- Struct field usage is no longer recorded under the field's bare name, where it produced false matches against package-level symbols
- Calling a method now counts as using its receiver type, so `cfg := lib.New(); cfg.Validate()` is still caught when `Config` itself is removed
- Methods of a type that was removed entirely are no longer listed separately from the type, which counted one break several times over
- `_test.go` files are now part of the usage analysis. Dependencies used only from tests (testify is the most common Go dependency bump) were reported as "module not found in project dependencies", and breaking changes in them went undetected
- Interface methods are compared and reported as `Name(params) results` instead of `func (example.com/pkg.Iface).Name(...)`. Besides being noisy, the receiver in the old form is the *embedded* interface for promoted methods, so a version that inlined an embedded interface reported its methods as removed and added at once
- Renaming a parameter or naming results is no longer reported as a signature change, for functions, methods and interface methods, including names nested in parameter types (`func F(cb func(old int))`). Signatures are compared by parameter and result types, variadicity and type parameters; reports still show the names
- Reports are now deterministic. Symbols, interface methods and usage locations were collected from maps and emitted in random order, so repeated runs over the same versions produced different output

### Changed
- The project no longer accepts pull requests; bug reports and feature requests are welcome as issues. CONTRIBUTING.md now describes what a useful report includes, and a pull request template states the policy
- README rewritten to be shorter and more direct. The Go Report Card badge, whose service is no longer available, is replaced by a pkg.go.dev badge
- Minimum Go version raised to 1.26 (was 1.21) to pick up `golang.org/x/tools` v0.52.0. Older x/tools releases cannot read the export data written by newer Go compilers ("export data version 4 is greater than maximum supported version 2" under Go 1.27), so the analysis failed for any project built with the current Go release. 1.26 and 1.27 are the supported Go releases
- CI now tests against Go 1.26 and 1.27 instead of 1.21 and 1.22
- Packages are named in reports by their path relative to the module (`foo/v1.Config` vs `bar/v1.Config`; the root package keeps its name), and JSON entries carry the full import path as `package`
- Reports now name symbols as `package.Symbol` (`slices.SortFunc`) and methods as `package.Type.Method` (`lib.Config.Validate`) instead of bare names, which were ambiguous once a module had more than one package. This changes the `name` field in JSON output, and the `type` field is now `method` for methods
- README is stored as UTF-8 instead of UTF-16, and documents the GitHub Action, `-markdown`, `-list-upgrades` and exit codes
- `-version` reports the real version instead of a hardcoded `0.1.0`: release binaries are stamped by GoReleaser, and `go install ...@vX.Y.Z` builds read it from their build info
- Removed QUICKSTART.md, INSTALL.md, PROJECT_STRUCTURE.md and CI_SETUP_SUMMARY.md, which duplicated the README or were out of date; CODE_OF_CONDUCT.md, previously empty, adopts the Contributor Covenant 2.1
- README claims corrected: no longer "production-ready", no batch mode, no claim that dependency code is never compiled; the example output is real, and Limitations lists known gaps and false positives
- CI installs staticcheck v0.8.1; v0.4.7 does not compile on Go 1.27
- Conflicting output flags (`-json`, `-html`, `-markdown`) are rejected before the analysis runs instead of after it
- Usage locations are reported relative to the project root with forward slashes (`internal/app/handler.go:42`) instead of as absolute paths, in every output format
- Exit codes now distinguish failure kinds: `0` no breaking changes, `1` breaking changes, `2` the analysis could not be completed. Previously a tool failure and a detected breaking change both exited `1`, so CI could not tell them apart. Documented in `-help`

### Added
- Initial implementation of go-semver-audit CLI tool
- API surface analysis for Go module dependencies
- Support for detecting removed functions, changed signatures, and interface modifications
- Usage-aware analysis (only reports breaking changes for APIs you use)
- Text and JSON output formats
- Verbose mode for detailed output
- Strict mode for CI/CD integration
- Optional unused dependency detection
- Comprehensive test suite with table-driven tests
- Example test data demonstrating common upgrade scenarios

### Documentation
- Comprehensive README with usage examples
- Quick start guide
- Contributing guidelines
- MIT license
- CI/CD workflow configuration

## [0.1.0] - 2025-12-06

### Added
- Initial release
- Core functionality for analyzing Go dependency upgrades
- Static analysis of exported API surfaces
- Breaking change detection
- Usage tracking in user code
- Multiple output formats (text, JSON)
- CLI with intuitive flags

---

[Unreleased]: https://github.com/devblac/go-semver-audit/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/devblac/go-semver-audit/releases/tag/v0.1.0

