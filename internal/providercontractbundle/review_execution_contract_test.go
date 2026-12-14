package providercontractbundle

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func TestReviewExecutionContractDecoupling(t *testing.T) {
	entries, err := canonicalOrchestrationEntries()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("orchestration entries = %d, want 0 for the Claude-only fork", len(entries))
	}
	file, err := parser.ParseFile(token.NewFileSet(), "bundle.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, imp := range file.Imports {
		if strings.Contains(imp.Path.Value, "/components/sdd") {
			t.Fatal("bundle imports SDD")
		}
	}
}
