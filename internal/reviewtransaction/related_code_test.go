package reviewtransaction

import (
	"slices"
	"strings"
	"testing"
)

func TestRelatedScanFindsEnclosingDeclarationOfBodyEdits(t *testing.T) {
	patch := "diff --git a/a.go b/a.go\n--- a/a.go\n+++ b/a.go\n@@ -4,5 +4,6 @@ import \"fmt\"\n \n func FormatAmount(cents int64) string {\n-\treturn \"x\"\n+\treturn \"y\"\n }\n@@ -20,3 +21,4 @@ func (s *Store) Load() error {\n \tx := 1\n+\ty := 2\n"
	var scan relatedScan
	scan.addPatch(patch, false)
	if got, want := scan.symbols(), []string{"FormatAmount", "Load"}; !slices.Equal(got, want) {
		t.Fatalf("symbols = %v, want %v", got, want)
	}
}

func TestRelatedScanIgnoresSymbolsOnlyAddedByANewFile(t *testing.T) {
	patch := "@@ -0,0 +1,3 @@\n+func Brand() int {\n+\treturn 1\n+}\n"
	var scan relatedScan
	scan.addPatch(patch, true)
	if got := scan.symbols(); len(got) != 0 {
		t.Fatalf("symbols = %v, want none", got)
	}
}

func TestRelatedDefinitionBlockEndsAtTheDeclarationScope(t *testing.T) {
	brace := "package p\n\ntype T struct {\n\tA int\n}\n\nfunc F() {}\n"
	if got, want := relatedDefinitionBlock(brace, 3), "type T struct {\n\tA int\n}"; got != want {
		t.Fatalf("brace block = %q, want %q", got, want)
	}
	python := "class T:\n    a = 1\n\n    def f(self):\n        pass\n\nclass U:\n    pass\n"
	got := relatedDefinitionBlock(python, 1)
	if !strings.Contains(got, "def f(self):") || strings.Contains(got, "class U") {
		t.Fatalf("indent block = %q", got)
	}
	long := "type T struct {\n" + strings.Repeat("\tA int\n", 100) + "}\n"
	if lines := strings.Count(relatedDefinitionBlock(long, 1), "\n") + 1; lines > relatedCodeTypeLines+1 {
		t.Fatalf("long block has %d lines, cap %d", lines, relatedCodeTypeLines)
	}
}

func TestRelatedPathsSkipVendorGeneratedAndTests(t *testing.T) {
	for _, excluded := range []string{"vendor/a/b.go", "x/node_modules/y.js", "api/z.pb.go", "testdata/golden/a.golden", "go.sum"} {
		if !isRelatedExcludedPath(excluded) {
			t.Errorf("%s should be excluded", excluded)
		}
	}
	if isRelatedExcludedPath("internal/cmd/export.go") {
		t.Error("ordinary source must not be excluded")
	}
	if !isRelatedTestPath("a/b_test.go") || isRelatedTestPath("a/b.go") {
		t.Error("test path classification is wrong")
	}
}

func TestRelatedScanKeepsProductionNamesThatStartWithTest(t *testing.T) {
	patch := "@@ -1,3 +1,3 @@ package p\n-func Testing() int { return 1 }\n+func Testing() int { return 2 }\n func TestHelper() {}\n"
	var scan relatedScan
	scan.addPatch(patch, false)
	if got := scan.symbols(); !slices.Contains(got, "Testing") {
		t.Fatalf("symbols = %v, want Testing kept", got)
	}
}
