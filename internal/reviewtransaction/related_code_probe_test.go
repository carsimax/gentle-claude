package reviewtransaction

import (
	"bytes"
	"strings"
	"sync"
	"testing"
)

// relatedProbe commits base, applies candidate (empty string deletes), commits
// it, and returns RelatedCode for the exact candidate revision.
func relatedProbe(t *testing.T, base, candidate map[string]string, afterCommit func(repo string)) (string, string, []byte) {
	t.Helper()
	requireSnapshotGit(t)
	repo := initSnapshotRepo(t)
	for p, c := range base {
		writeSnapshotFile(t, repo, p, c)
	}
	gitSnapshot(t, repo, "add", "-A")
	gitSnapshot(t, repo, "commit", "-qm", "base")
	for p, c := range candidate {
		if c == "\x00delete" {
			gitSnapshot(t, repo, "rm", "-q", "--", p)
			continue
		}
		writeSnapshotFile(t, repo, p, c)
	}
	gitSnapshot(t, repo, "add", "-A")
	gitSnapshot(t, repo, "commit", "-qm", "candidate")
	rev := strings.TrimSpace(gitSnapshot(t, repo, "rev-parse", "HEAD"))
	if afterCommit != nil {
		afterCommit(repo)
	}
	snapshot, err := (SnapshotBuilder{Repo: repo}).Build(t.Context(), Target{Kind: TargetExactRevision, Revision: rev})
	if err != nil {
		t.Fatal(err)
	}
	inspector, err := (SnapshotBuilder{Repo: repo}).PrepareCandidateInspector(t.Context(), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = inspector.Close() })
	out, err := inspector.RelatedCode(t.Context())
	if err != nil {
		t.Fatalf("RelatedCode error = %v", err)
	}
	return repo, rev, out
}

const probeAmount = "package ledger\n\nfunc FormatAmount(c int64) string {\n\treturn \"x\"\n}\n"
const probeAmount2 = "package ledger\n\nfunc FormatAmount(c int64) string {\n\treturn \"y\"\n}\n"

func TestProbeRelatedCodeIgnoresLiveWorktree(t *testing.T) {
	base := map[string]string{"ledger/amount.go": probeAmount, "cmd/use.go": "package main\n\nvar a = ledger.FormatAmount(1)\n"}
	_, _, out := relatedProbe(t, base, map[string]string{"ledger/amount.go": probeAmount2}, func(repo string) {
		writeSnapshotFile(t, repo, "cmd/use.go", "package main\n\nvar LIVE = ledger.FormatAmount(99)\n")
		writeSnapshotFile(t, repo, "cmd/untracked.go", "package main\n\nvar U = ledger.FormatAmount(7)\n")
	})
	s := string(out)
	t.Logf("%s", s)
	if !strings.Contains(s, "cmd/use.go:3: var a = ledger.FormatAmount(1)") || strings.Contains(s, "LIVE") || strings.Contains(s, "untracked") {
		t.Fatalf("related code read the live worktree:\n%s", s)
	}
}

func TestProbeRelatedCodePathWithSpacesBinaryHugeAndNonGo(t *testing.T) {
	base := map[string]string{
		"ledger/amount.go":  probeAmount,
		"my dir/call er.go": "package main\n\nvar s = ledger.FormatAmount(2)\n",
		"assets/blob.bin":   "\x00\x01FormatAmount\x00\n",
		"py/total.py":       "def compute_total(rows):\n    return 1\n",
		"py/use.py":         "from total import compute_total\nprint(compute_total([]))\n",
		"web/fmt.ts":        "export function formatMoney(c: number): string {\n  return 'x'\n}\n",
		"web/use.ts":        "import { formatMoney } from './fmt'\nconsole.log(formatMoney(1))\n",
	}
	cand := map[string]string{
		"ledger/amount.go": probeAmount2,
		"py/total.py":      "def compute_total(rows):\n    return 2\n",
		"web/fmt.ts":       "export function formatMoney(c: number): string {\n  return 'y'\n}\n",
	}
	_, _, out := relatedProbe(t, base, cand, nil)
	s := string(out)
	t.Logf("%d bytes\n%s", len(s), s)
	for _, want := range []string{"my dir/call er.go:3:", "py/use.py:", "web/use.ts:"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(s, "blob.bin") {
		t.Errorf("binary file leaked")
	}
	if len(s) > MaxRelatedCodeBytes {
		t.Errorf("over cap: %d", len(s))
	}
}

func TestProbeRelatedCodeDeletedAndRenamedFiles(t *testing.T) {
	base := map[string]string{
		"ledger/amount.go": probeAmount,
		"ledger/old.go":    "package ledger\n\nfunc Moved(x int) int {\n\treturn x\n}\n",
		"cmd/use.go":       "package main\n\nvar a = ledger.FormatAmount(1)\nvar b = ledger.Moved(1)\n",
	}
	cand := map[string]string{
		"ledger/amount.go": "\x00delete",
		"ledger/old.go":    "\x00delete",
		"ledger/new.go":    "package ledger\n\nfunc Moved(x int) int {\n\treturn x + 1\n}\n",
	}
	_, _, out := relatedProbe(t, base, cand, nil)
	s := string(out)
	t.Logf("%s", s)
	if !strings.Contains(s, "References to FormatAmount") || !strings.Contains(s, "References to Moved") {
		t.Fatalf("deleted/renamed declarations lost their callers:\n%s", s)
	}
}

func TestProbeRelatedCodeMarkdownProseYieldsNoSymbols(t *testing.T) {
	base := map[string]string{"docs/guide.md": "# Guide\n\nintro\n", "a/b.go": "package a\n\n// the value\nvar the = 1\n"}
	_, _, out := relatedProbe(t, base, map[string]string{"docs/guide.md": "# Guide\n\nintro\nrecord the result, then type the command\n"}, nil)
	if len(out) != 0 {
		t.Fatalf("prose produced related code:\n%s", out)
	}
}

func TestProbeRelatedCodeConcurrentCallsAgree(t *testing.T) {
	requireSnapshotGit(t)
	base := map[string]string{"ledger/amount.go": probeAmount, "cmd/use.go": "package main\n\nvar a = ledger.FormatAmount(1)\n"}
	repo, rev, first := relatedProbe(t, base, map[string]string{"ledger/amount.go": probeAmount2}, nil)
	snapshot, err := (SnapshotBuilder{Repo: repo}).Build(t.Context(), Target{Kind: TargetExactRevision, Revision: rev})
	if err != nil {
		t.Fatal(err)
	}
	inspector, err := (SnapshotBuilder{Repo: repo}).PrepareCandidateInspector(t.Context(), snapshot)
	if err != nil {
		t.Fatal(err)
	}
	defer inspector.Close()
	var wg sync.WaitGroup
	results := make([][]byte, 8)
	for i := range results {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out, err := inspector.RelatedCode(t.Context())
			if err != nil {
				t.Error(err)
			}
			results[i] = out
		}()
	}
	wg.Wait()
	for _, r := range results {
		if !bytes.Equal(r, first) {
			t.Fatalf("concurrent result differs")
		}
	}
}

func TestProbeRelatedCodeTypeBlocksBounded(t *testing.T) {
	big := "package ledger\n\ntype Alpha struct {\n" + strings.Repeat("\tFieldWithAVeryLongNameNumber int // padding padding padding\n", 60) + "}\n"
	base := map[string]string{
		"ledger/alpha.go": big,
		"ledger/beta.go":  "package ledger\n\ntype Beta struct {\n\tA int\n}\n",
		"ledger/gamma.go": "package ledger\n\ntype Gamma struct {\n\tA int\n}\n",
		"ledger/delta.go": "package ledger\n\ntype Delta struct {\n\tA int\n}\n",
		"ledger/use.go":   "package ledger\n\nfunc Use() {}\n",
	}
	cand := map[string]string{"ledger/use.go": "package ledger\n\nfunc Use() {\n\t_ = Alpha{}\n\t_ = Beta{}\n\t_ = Gamma{}\n\t_ = Delta{}\n}\n"}
	_, _, out := relatedProbe(t, base, cand, nil)
	s := string(out)
	t.Logf("%d bytes\n%s", len(s), s)
	if n := strings.Count(s, "Definition of "); n > 3 {
		t.Errorf("%d type blocks, cap 3", n)
	}
	defBytes := 0
	if i := strings.Index(s, "Definition of "); i >= 0 {
		defBytes = len(s) - i
	}
	if defBytes > 3*1024 {
		t.Errorf("type blocks %d bytes, sub-budget 3072", defBytes)
	}
}
