package contract_test

import (
	"path/filepath"
	"testing"

	"github.com/opus-domini/faber/internal/portal"
)

func TestDocsSidebar(t *testing.T) {
	docsRoot := filepath.Join("..", "..", "docs")
	errs, err := portal.CheckSidebar(docsRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, msg := range errs {
		t.Error(msg)
	}
}
