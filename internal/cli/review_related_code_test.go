package cli

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/carsimax/gentle-claude/v5/internal/model"
	"github.com/carsimax/gentle-claude/v5/internal/reviewtransaction"
)

const relatedCodeHeader = "GENTLE_AI_REVIEW_RELATED_CODE"

const relatedAmountBase = "package ledger\n\nimport \"fmt\"\n\n// FormatAmount renders cents as dollars.\nfunc FormatAmount(cents int64) string {\n\treturn fmt.Sprintf(\"%d.%02d\", cents/100, cents%100)\n}\n"

const relatedAmountChanged = "package ledger\n\nimport \"fmt\"\n\n// FormatAmount renders cents as dollars.\nfunc FormatAmount(cents int64) string {\n\tdollars := cents / 100\n\treturn fmt.Sprintf(\"%d,%03d.%02d\", dollars/1000, dollars%1000, cents%100)\n}\n"

const relatedEntryBase = "package ledger\n\n// Entry is one stored ledger line.\ntype Entry struct {\n\tDescription string\n\tAmount      int64\n\tCategory    string\n}\n"

const relatedStoreChanged = "package ledger\n\ntype record struct {\n\tDescription string\n\tAmount      int64\n}\n\nfunc Save(entries []Entry) []record {\n\tout := make([]record, 0, len(entries))\n\tfor _, e := range entries {\n\t\tout = append(out, record{Description: e.Description, Amount: e.Amount})\n\t}\n\treturn out\n}\n"

// newRelatedCodeReview commits base files, applies the candidate files on top,
// starts a review, and returns the lens-context argv inputs.
func newRelatedCodeReview(t *testing.T, base, candidate map[string]string) []string {
	t.Helper()
	reviewEnabledHome(t)
	repo := initReviewCLIRepo(t)
	for path, contents := range base {
		writeReviewStartCandidate(t, repo, path, contents, 0o644)
	}
	runReviewCLIGit(t, repo, "add", "-A")
	runReviewCLIGit(t, repo, "commit", "-qm", "related-code base")
	for path, contents := range candidate {
		writeReviewStartCandidate(t, repo, path, contents, 0o644)
	}
	started := runNegotiatedReviewStart(t, repo, "related-code")
	return []string{
		"--cwd", repo,
		"--repository-context", started.RepositoryContext.Handle,
		"--expected-revision", started.RepositoryContext.Revision,
		"--lineage", started.LineageID, "--target", started.RepositoryContext.TargetIdentity,
		"--lens", started.SelectedLenses[0], "--order", "0",
	}
}

func relatedCodeBlock(t *testing.T, args []string) string {
	t.Helper()
	return lensContextBlock(t, args, args[slices.Index(args, "--lens")+1])
}

// relatedSection returns the text of the related-code section, or "" when the
// block carries none.
func relatedSection(block string) string {
	_, rest, found := strings.Cut(block, "\n"+relatedCodeHeader+"\n")
	if !found {
		return ""
	}
	section, _, _ := strings.Cut(rest, "\n"+relatedCodeHeader+"_END\n")
	return section
}

func relatedBase() map[string]string {
	return map[string]string{
		"ledger/amount.go":   relatedAmountBase,
		"ledger/entry.go":    relatedEntryBase,
		"cmd/export.go":      "package main\n\nfunc export(e ledger.Entry) string {\n\treturn ledger.FormatAmount(e.Amount)\n}\n",
		"cmd/summary.go":     "package main\n\nfunc summary(total int64) string {\n\treturn \"total: \" + ledger.FormatAmount(total)\n}\n",
		"ledger/parse.go":    "package ledger\n\nfunc ParseAmount(s string) int64 { return 0 }\n",
		"vendor/dep/dep.go":  "package dep\n\nvar x = ledger.FormatAmount(1)\n",
		"api/zz.pb.go":       "package api\n\nvar y = ledger.FormatAmount(2)\n",
		"README.md":          "# ledger\n",
		"cmd/export_test.go": "package main\n\nfunc TestExport() { _ = ledger.FormatAmount(3) }\n",
	}
}

func TestLensContextRelatedCodeListsCallersInUntouchedFiles(t *testing.T) {
	args := newRelatedCodeReview(t, relatedBase(), map[string]string{"ledger/amount.go": relatedAmountChanged})
	block := relatedCodeBlock(t, args)
	section := relatedSection(block)
	if section == "" {
		t.Fatalf("block has no related-code section:\n%s", block)
	}
	t.Logf("related section:\n%s", section)
	for _, want := range []string{
		"cmd/export.go:4:", "ledger.FormatAmount(e.Amount)",
		"cmd/summary.go:4:", "ledger.FormatAmount(total)",
	} {
		if !strings.Contains(section, want) {
			t.Errorf("related code lacks %q:\n%s", want, section)
		}
	}
	for _, unwanted := range []string{"vendor/dep/dep.go", "api/zz.pb.go", "ledger/amount.go:"} {
		if strings.Contains(section, unwanted) {
			t.Errorf("related code includes %q, which is vendor, generated, or in the diff:\n%s", unwanted, section)
		}
	}
	if strings.Index(section, "cmd/export.go") > strings.Index(section, "cmd/export_test.go") && strings.Contains(section, "cmd/export_test.go") {
		t.Errorf("a test file is listed before its production sibling:\n%s", section)
	}
	// The section sits after every patch and before the terminator, and the
	// reviewer is told what it is and that it is not part of the candidate.
	if strings.Index(block, relatedCodeHeader+"\n") < strings.LastIndex(block, "GENTLE_AI_REVIEW_PATCH_END") {
		t.Errorf("related code precedes a patch section")
	}
	if !strings.Contains(block, relatedCodeHeader) || !strings.Contains(block, "not part of the candidate") {
		t.Errorf("instruction does not describe the related-code section")
	}
	if !strings.HasSuffix(strings.TrimSpace(block), reviewLensContextTerminator) {
		t.Errorf("block does not end with the terminator")
	}
}

func TestLensContextRelatedCodeIncludesOutOfDiffTypeDefinition(t *testing.T) {
	args := newRelatedCodeReview(t, relatedBase(), map[string]string{"ledger/store.go": relatedStoreChanged})
	section := relatedSection(relatedCodeBlock(t, args))
	t.Logf("related section:\n%s", section)
	for _, want := range []string{"ledger/entry.go", "type Entry struct {", "Category    string"} {
		if !strings.Contains(section, want) {
			t.Errorf("related code lacks %q:\n%s", want, section)
		}
	}
	if strings.Contains(section, "type record struct") {
		t.Errorf("a type defined inside the diff must not be repeated:\n%s", section)
	}
}

func TestLensContextRelatedCodeRespectsTheCapAndIsDeterministic(t *testing.T) {
	base := relatedBase()
	for i := 0; i < 80; i++ {
		base[fmt.Sprintf("cmd/many%02d.go", i)] = "package main\n\nfunc many() string {\n\treturn ledger.FormatAmount(1) + ledger.FormatAmount(2) + \"" + strings.Repeat("x", 100) + "\"\n}\n"
	}
	args := newRelatedCodeReview(t, base, map[string]string{"ledger/amount.go": relatedAmountChanged})
	first := relatedCodeBlock(t, args)
	section := relatedSection(first)
	if section == "" {
		t.Fatalf("no related-code section")
	}
	if len(section) > reviewtransaction.MaxRelatedCodeBytes {
		t.Fatalf("related code is %d bytes, cap %d", len(section), reviewtransaction.MaxRelatedCodeBytes)
	}
	if second := relatedCodeBlock(t, args); second != first {
		t.Fatalf("two materializations of the same frozen candidate differ")
	}
	var paths []string
	for _, line := range strings.Split(section, "\n") {
		if rest, ok := strings.CutPrefix(line, "  "); ok && strings.Contains(rest, ".go:") {
			paths = append(paths, rest[:strings.Index(rest, ":")])
		}
	}
	if !slices.IsSorted(paths) {
		t.Fatalf("reference paths are not in deterministic order: %v", paths)
	}
}

func TestLensContextNoRelatedSectionWithoutRelatedReferences(t *testing.T) {
	base := map[string]string{"notes/a.txt": "alpha\n", "tool/solo.go": "package tool\n\nfunc Solo() int { return 1 }\n"}
	args := newRelatedCodeReview(t, base, map[string]string{"tool/solo.go": "package tool\n\nfunc Solo() int { return 2 }\n"})
	block := relatedCodeBlock(t, args)
	if strings.Contains(block, relatedCodeHeader) || strings.Contains(block, "Related code.") {
		t.Fatalf("block mentions related code although nothing relates:\n%s", block)
	}
}

// TestLensContextWithoutRelatedCodeKeepsPreviousInstruction pins the
// pre-existing reviewer charge: a candidate with no related code receives the
// same instruction bytes as before, with no related-code paragraph.
func TestLensContextWithoutRelatedCodeKeepsPreviousInstruction(t *testing.T) {
	_, args, _, _ := newCandidateInspectionReview(t, "candidate\n", false)
	block := lensContextBlock(t, args, args[slices.Index(args, "--lens")+1])
	binding := reviewLensContextBinding{Lens: args[slices.Index(args, "--lens")+1]}
	instruction, err := reviewLensContextInstructionText(binding, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(block, instruction) {
		t.Fatalf("instruction changed for a candidate without related code")
	}
	if strings.Contains(block, relatedCodeHeader) {
		t.Fatalf("unrelated candidate gained a related-code section")
	}
}

type relatedCodeInspector struct {
	lensContextBudgetInspector
	related []byte
}

func (inspector relatedCodeInspector) RelatedCode(context.Context) ([]byte, error) {
	return inspector.related, nil
}

// TestLensContextRelatedCodeNeverCausesBudgetRefusal proves related code only
// uses leftover budget: a candidate that fits without it is never refused
// because of it.
func TestLensContextRelatedCodeNeverCausesBudgetRefusal(t *testing.T) {
	runtime := string(model.AgentClaudeCode)
	budget := reviewLensContextRuntimeBudget(runtime)
	frozen := reviewtransaction.FrozenCandidateContext{
		BaseTree: "sha256:base", CandidateTree: "sha256:candidate",
		ChangedPathManifest: []reviewtransaction.ChangedPathManifestEntry{{Path: "alpha.go"}},
	}
	binding := reviewLensContextBinding{
		Lineage: "lineage", Target: "sha256:target", Lens: "review-reliability", Order: 0,
		Revision: "sha256:revision", RepositoryContext: "rctx2_handle", SubjectHash: "sha256:subject",
	}
	build := func(patchBytes int, related []byte) ([]byte, error) {
		deps := reviewLensContextDeps{
			inspect: func(_ context.Context, _ reviewLensCandidateInspector, operation string, _ int, _ string) ([]byte, error) {
				switch operation {
				case "name-status":
					return []byte("M\talpha.go\n"), nil
				case "numstat":
					return []byte("1\t0\talpha.go\n"), nil
				case "patch":
					return []byte("+" + strings.Repeat("a", patchBytes-1)), nil
				}
				return nil, fmt.Errorf("unexpected inspection %q", operation)
			},
		}
		inspector := relatedCodeInspector{lensContextBudgetInspector{frozen: frozen}, related}
		return reviewLensContextBlock(t.Context(), deps, inspector, binding, reviewtransaction.ArtifactSubject{SubjectHash: "sha256:subject"}, frozen, runtime)
	}
	related := []byte("FormatAmount cmd/export.go:4: use\n")

	small, err := build(100, related)
	if err != nil || !strings.Contains(string(small), relatedCodeHeader+"\n") {
		t.Fatalf("a small candidate lost its related code: err=%v", err)
	}
	// The largest patch that fits without related code.
	low, high := 1, budget
	for low < high {
		probe := (low + high + 1) / 2
		if _, err := build(probe, nil); err != nil {
			high = probe - 1
			continue
		}
		low = probe
	}
	block, err := build(low, related)
	if err != nil {
		t.Fatalf("related code turned an admitted candidate into %v", err)
	}
	if strings.Contains(string(block), relatedCodeHeader) {
		t.Fatalf("related code was added past the budget")
	}
	if len(block) > budget {
		t.Fatalf("block is %d bytes, budget %d", len(block), budget)
	}
}

type failingRelatedInspector struct{ lensContextBudgetInspector }

func (failingRelatedInspector) RelatedCode(context.Context) ([]byte, error) {
	return nil, &reviewtransaction.GitOutputLimitError{Args: []string{"grep"}, Limit: 1}
}

func TestLensContextRelatedCodeFailureDegradesToNoSection(t *testing.T) {
	frozen := reviewtransaction.FrozenCandidateContext{BaseTree: "sha256:base", CandidateTree: "sha256:candidate",
		ChangedPathManifest: []reviewtransaction.ChangedPathManifestEntry{{Path: "alpha.go"}}}
	binding := reviewLensContextBinding{Lineage: "lineage", Target: "sha256:target", Lens: "review-reliability",
		Revision: "sha256:revision", RepositoryContext: "rctx2_handle", SubjectHash: "sha256:subject"}
	deps := reviewLensContextDeps{inspect: func(_ context.Context, _ reviewLensCandidateInspector, op string, _ int, _ string) ([]byte, error) {
		switch op {
		case "name-status":
			return []byte("M\talpha.go\n"), nil
		case "numstat":
			return []byte("1\t0\talpha.go\n"), nil
		}
		return []byte("+a\n"), nil
	}}
	block, err := reviewLensContextBlock(t.Context(), deps, failingRelatedInspector{lensContextBudgetInspector{frozen: frozen}},
		binding, reviewtransaction.ArtifactSubject{SubjectHash: "sha256:subject"}, frozen, "claude-code")
	if err != nil || strings.Contains(string(block), relatedCodeHeader) {
		t.Fatalf("err=%v, related section present=%v", err, strings.Contains(string(block), relatedCodeHeader))
	}
}

type errRelatedInspector struct {
	lensContextBudgetInspector
	err error
}

func (inspector errRelatedInspector) RelatedCode(context.Context) ([]byte, error) {
	return nil, inspector.err
}

func relatedCodeErrorBlock(t *testing.T, ctx context.Context, relatedErr error) ([]byte, error) {
	t.Helper()
	frozen := reviewtransaction.FrozenCandidateContext{BaseTree: "sha256:base", CandidateTree: "sha256:candidate",
		ChangedPathManifest: []reviewtransaction.ChangedPathManifestEntry{{Path: "alpha.go"}}}
	binding := reviewLensContextBinding{Lineage: "lineage", Target: "sha256:target", Lens: "review-reliability",
		Revision: "sha256:revision", RepositoryContext: "rctx2_handle", SubjectHash: "sha256:subject"}
	deps := reviewLensContextDeps{inspect: func(_ context.Context, _ reviewLensCandidateInspector, op string, _ int, _ string) ([]byte, error) {
		switch op {
		case "name-status":
			return []byte("M\talpha.go\n"), nil
		case "numstat":
			return []byte("1\t0\talpha.go\n"), nil
		}
		return []byte("+a\n"), nil
	}}
	return reviewLensContextBlock(ctx, deps, errRelatedInspector{lensContextBudgetInspector{frozen: frozen}, relatedErr},
		binding, reviewtransaction.ArtifactSubject{SubjectHash: "sha256:subject"}, frozen, "claude-code")
}

func TestLensContextRelatedCodePerCommandTimeoutDegradesToNoSection(t *testing.T) {
	timeout := &reviewtransaction.GitCommandTimeoutError{Args: []string{"grep"}, Timeout: 120 * time.Second, Cause: context.DeadlineExceeded}
	block, err := relatedCodeErrorBlock(t, t.Context(), fmt.Errorf("related code: %w", timeout))
	if err != nil || strings.Contains(string(block), relatedCodeHeader) {
		t.Fatalf("err=%v, related section present=%v", err, strings.Contains(string(block), relatedCodeHeader))
	}
}

func TestLensContextRelatedCodeCancelledOuterContextStillFailsTheBlock(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := relatedCodeErrorBlock(t, ctx, context.Canceled); err == nil {
		t.Fatal("a cancelled outer context must still fail the block")
	}
}
