package audit

import (
	"testing"
)

func FuzzParseMakefileCoverage(f *testing.F) {
	f.Add("COVERAGE_PROFILE ?= .work/tmp/coverage.out\nCOVERAGE_HTML ?= .work/tmp/coverage.html\n")
	f.Add("COVERAGE_PROFILE ?= $(if $(CI),coverage.txt,.work/tmp/coverage.out)\n")
	f.Add("ifdef CI\n  COVERAGE_PROFILE := coverage.txt\nelse\n  COVERAGE_PROFILE ?= .work/tmp/coverage.out\nendif\n")
	f.Add("COVERAGE_PROFILE := $(if $(A),$(if $(B),.work/tmp/b.out,coverage.txt),.work/tmp/c.out)\n")
	f.Add("test:\n\tCOVERAGE_PROFILE=coverage.txt go test ./...\n")
	f.Add("COVERAGE_PROFILE ?= \\\n  .work/tmp/coverage.out\n")
	f.Add("COVERAGE_PROFILE := $(if $(CI),.work/tmp/a\n")
	f.Add("test-coverage: private COVERAGE_PROFILE := coverage.txt\n")
	f.Add("define MSG\n  COVERAGE_PROFILE := coverage.txt\nendef\n")
	f.Add("$(info note: hi)\n\tCOVERAGE_PROFILE := coverage.txt\n")
	f.Add("")

	f.Fuzz(func(t *testing.T, raw string) {
		assignments := parseMakefileCoverageAssignments(raw)
		for _, a := range assignments {
			if a.line < 1 {
				t.Fatalf("assignment line = %d, want >= 1 (%+v)", a.line, a)
			}
			if a.name != "COVERAGE_PROFILE" && a.name != "COVERAGE_HTML" {
				t.Fatalf("unexpected variable name %q", a.name)
			}
			_ = isWorkTmpCoverageExpr(a.value, 0)
		}
		_ = isWorkTmpCoverageExpr(raw, 0)
		if isWorkTmpCoverageExpr(".work/tmp/../"+raw, 0) {
			t.Fatalf("accepted parent traversal under .work/tmp/: %q", ".work/tmp/../"+raw)
		}
	})
}
