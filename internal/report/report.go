// Package report formats dependency upgrade results.
package report

import "github.com/devblac/go-semver-audit/internal/analyzer"

// changesOrEmpty treats a missing diff as empty without modifying the result.
func changesOrEmpty(result *analyzer.Result) *analyzer.Diff {
	if result.Changes == nil {
		return &analyzer.Diff{}
	}
	return result.Changes
}
