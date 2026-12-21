package spec

import (
	"errors"
	"testing"
)

func TestReviewRejectsOverlappingReplacements(t *testing.T) {
	for _, other := range []reviewReplacement{{1, 3, "shorter"}, {2, 5, "across"}, {2, 2, "inside"}} {
		b := reviewBatch{
			doc:     &Document{source: []byte("abcdef")},
			patches: []reviewReplacement{{1, 4, "first"}, other},
		}
		out, err := b.result()
		var problem *RequirementError
		if !errors.As(err, &problem) || problem.Reason != duplicateTarget || out != nil {
			t.Fatalf("overlap with %+v produced %q, %v", other, out, err)
		}
	}
}
