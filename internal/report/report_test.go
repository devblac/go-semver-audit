package report

import (
	"strings"
	"testing"

	"github.com/devblac/go-semver-audit/internal/analyzer"
)

func TestFormatNilChanges(t *testing.T) {
	for _, tt := range []struct {
		name   string
		format func(*analyzer.Result) (string, error)
	}{
		{"text", func(r *analyzer.Result) (string, error) { return FormatText(r, true) }},
		{"json", FormatJSON},
		{"html", FormatHTML},
		{"markdown", FormatMarkdown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := analyzer.Result{
				Module:     "example.com/lib",
				OldVersion: "v1.0.0",
				NewVersion: "v1.0.1",
				UnusedDeps: []string{"example.com/unused"},
			}
			empty := result
			empty.Changes = &analyzer.Diff{}
			want, err := tt.format(&empty)
			if err != nil {
				t.Fatalf("format empty changes: %v", err)
			}

			got, err := tt.format(&result)
			if err != nil {
				t.Fatalf("format nil changes: %v", err)
			}
			if got != want {
				t.Errorf("nil changes report = %q, want %q", got, want)
			}
			if !strings.Contains(got, "example.com/unused") {
				t.Error("report omitted the unused dependency")
			}
			if result.Changes != nil {
				t.Error("formatting modified result.Changes")
			}
		})
	}
}
