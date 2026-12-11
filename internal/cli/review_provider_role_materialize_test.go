package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/model"
	"github.com/gentleman-programming/gentle-ai/v5/internal/reviewtransaction"
)

// piRefuterReview builds a reviewing authority whose one captured lens carries
// a severe inferential finding, so the transaction-wide refuter batch is
// required before terminal closure.
func piRefuterReview(t *testing.T) (string, reviewtransaction.CompactStore, reviewtransaction.CompactRecord, string) {
	t.Helper()
	repo, started, store, record := newArtifactReview(t, false)
	result := admittedReviewerResultForTest(t, repo, record, record.State.SelectedLenses[0], 0)
	result.Findings = []facadeFinding{{
		ID: "R3-001", Location: "tracked.txt:1", Severity: "CRITICAL", Claim: "candidate failure",
		ProofRefs: []string{"tracked.txt:1 candidate-specific proof"}, EvidenceClass: reviewtransaction.EvidenceInferential,
		CausalDisposition: reviewtransaction.CausalBehaviorActivated,
	}}
	input := filepath.Join(t.TempDir(), "result.json")
	writeReviewCLIJSON(t, input, result)
	if err := RunReviewCaptureResult([]string{
		"--cwd", repo, "--lineage", started.LineageID, "--target", record.State.InitialSnapshot.Identity,
		"--lens", record.State.SelectedLenses[0], "--order", "0", "--input", input,
	}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	updated, loadErr := store.Load()
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	record = updated
	handle, err := reviewtransaction.DeriveReviewRepositoryContextHandle(t.Context(), repo, reviewtransaction.ReviewRepositoryContextBinding{
		LineageID: record.State.LineageID, TargetIdentity: record.State.InitialSnapshot.Identity, Revision: record.State.CapturePhaseRevision,
	})
	if err != nil {
		t.Fatal(err)
	}
	return repo, store, record, handle
}

func piRefuterBinding(repo string, record reviewtransaction.CompactRecord, handle string) []string {
	return []string{
		"--cwd", repo,
		"--repository-context", handle, "--lineage", record.State.LineageID,
		"--target", record.State.InitialSnapshot.Identity, "--expected-revision", record.State.CapturePhaseRevision,
	}
}

func piRefuterRawResult(t *testing.T, repo string, store reviewtransaction.CompactStore, record reviewtransaction.CompactRecord) []byte {
	t.Helper()
	request, err := reviewProviderNewRefuterRequest(t.Context(), repo, store.Dir, record.State, record.State.CapturePhaseRevision)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(facadeRefuterResult{RequestHash: request.RequestHash, Results: []facadeRefuterOutcome{{
		FindingID: "R3-001", Outcome: reviewtransaction.OutcomeCorroborated, ProofRefs: []string{"independent reproduction"},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestLastCleanReviewerCaptureNeverStrandsARefuterSlot(t *testing.T) {
	reviewEnabledHome(t)
	repo, started, store, record := newArtifactReview(t, false)
	input := filepath.Join(t.TempDir(), "result.json")
	if err := os.WriteFile(input, admittedReviewerPayloadForTest(t, repo, record, record.State.SelectedLenses[0], 0), 0o600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := RunReviewCaptureResult([]string{
		"--cwd", repo, "--lineage", started.LineageID, "--target", record.State.InitialSnapshot.Identity,
		"--lens", record.State.SelectedLenses[0], "--order", "0", "--input", input,
	}, &output); err != nil {
		t.Fatal(err)
	}
	var terminal reviewLastEventClosureResult
	decodeStrictReviewJSON(t, output.Bytes(), &terminal)
	if terminal.Operation != "review/capture-result" || terminal.State != reviewtransaction.StateApproved {
		t.Fatalf("clean terminal capture = %#v", terminal)
	}
	assertApprovedCompactAuthorityBurned(t, store, started.LineageID)
}

// TestHostileProviderRoleCaptureTransitionsFailClosedWithoutPanic decodes
// hostile role-capture transitions -- zero arguments, and a truncated
// argument vector -- and requires a typed refusal from Validate(), never a
// panic from unguarded slice arithmetic over the argument count.
func TestHostileProviderRoleCaptureTransitionsFailClosedWithoutPanic(t *testing.T) {
	for _, test := range []struct {
		name      string
		operation string
		arguments string
	}{
		{name: "refuter with zero arguments", operation: "review.capture-refuter", arguments: `[]`},
		{name: "validation with zero arguments", operation: "review.capture-validation", arguments: `[]`},
		{
			name: "refuter with a truncated argument vector", operation: "review.capture-refuter",
			arguments: `[{"name":"lineage","value":"hostile"}]`,
		},
		{
			name: "validation with a truncated argument vector", operation: "review.capture-validation",
			arguments: `[{"name":"lineage","value":"hostile"}]`,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			payload := `{"kind":"collect","reason_code":"provider_refuter_required","collect":{"inputs":[{` +
				`"name":"provider_refuter","schema":"` + reviewRefuterSchemaID + `",` +
				`"capture_operation":"` + test.operation + `","arguments":` + test.arguments + `}]}}`
			var transition ReviewNextTransition
			if err := json.Unmarshal([]byte(payload), &transition); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if recovered := recover(); recovered != nil {
					t.Fatalf("hostile role capture transition panicked: %v", recovered)
				}
			}()
			if err := transition.Validate(); err == nil {
				t.Fatal("hostile role capture transition validated")
			}
		})
	}
}

func TestReviewCaptureValidationBindsFrozenRequestHash(t *testing.T) {
	reviewEnabledHome(t)
	repo, lineage, request := providerCorrectionReadyWithoutVerificationEvidence(t)
	store, err := reviewtransaction.CompactAuthoritativeStore(t.Context(), repo, lineage)
	if err != nil {
		t.Fatal(err)
	}
	record, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	handle, err := reviewtransaction.DeriveReviewRepositoryContextHandle(t.Context(), repo, reviewtransaction.ReviewRepositoryContextBinding{LineageID: request.LineageID, TargetIdentity: request.CorrectionTargetIdentity, Revision: request.ExpectedRevision})
	if err != nil {
		t.Fatal(err)
	}
	binding := []string{
		"--cwd", repo,
		"--repository-context", handle, "--lineage", lineage,
		"--target", request.CorrectionTargetIdentity, "--expected-revision", record.State.CapturePhaseRevision,
	}
	stale := append(slices.Clone(binding), "--request-hash", "sha256:"+strings.Repeat("0", 64),
		"--agent", string(model.AgentClaudeCode), "--execute=true")
	err = RunReview(append([]string{"capture-validation"}, stale...), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "request hash does not match") {
		t.Fatalf("stale validation request hash refusal = %v", err)
	}
	missing := append(slices.Clone(binding), "--agent", string(model.AgentClaudeCode), "--execute=true")
	err = RunReview(append([]string{"capture-validation"}, missing...), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "--request-hash") {
		t.Fatalf("missing validation request hash refusal = %v", err)
	}
}

func recordHasAdmittedRole(state reviewtransaction.CompactState, role reviewtransaction.CompactRole) bool {
	for _, entry := range state.AdmittedRoleResults {
		if entry.Role == role {
			return true
		}
	}
	return false
}

// TestRefuterRequestCarriesTheFindingClaimText is #3482: the compiled refuter
// batch listed each inferential finding as finding_id plus proof locations
// only, so the refuter had no proposition to corroborate or refute and could
// honestly return nothing but inconclusive, which escalates every lineage.
func TestRefuterRequestCarriesTheFindingClaimText(t *testing.T) {
	reviewEnabledHome(t)
	repo, _, record, handle := piRefuterReview(t)
	handle = rctx2ReviewRepositoryContextForTest(t, repo, reviewtransaction.ReviewRepositoryContextBinding{
		LineageID: record.State.LineageID, TargetIdentity: record.State.InitialSnapshot.Identity, Revision: record.State.CapturePhaseRevision,
	})
	prompt := bytes.NewBufferString(materializeRequestContextRefuter(t, piRefuterBinding(repo, record, handle)))
	if !strings.Contains(prompt.String(), `"finding_id":"R3-001"`) || !strings.Contains(prompt.String(), `"claim":"candidate failure"`) {
		t.Fatalf("refuter request omits the finding's claim text; the refuter can only return inconclusive:\n%s", prompt.String())
	}
}

// Roles receive exactly the evidence policy a lens uses: full dependency-lock
// patches and metadata-only nonsemantic generated outputs.
func TestReviewProviderMaterializeEvidenceSummarizesGeneratedPaths(t *testing.T) {
	reviewEnabledHome(t)
	repo := initReviewCLIRepo(t)
	writeGeneratedSummaryCandidateFixture(t, repo)
	snapshot, err := (reviewtransaction.SnapshotBuilder{Repo: repo}).Build(context.Background(), reviewtransaction.Target{
		Kind: reviewtransaction.TargetCurrentChanges, IntendedUntracked: []string{},
	})
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := reviewProviderMaterializeEvidence(context.Background(), repo, "claude-code", snapshot)
	if err != nil {
		t.Fatalf("materialize evidence: %v", err)
	}
	byPath := make(map[string]string, len(evidence))
	for _, item := range evidence {
		byPath[item.Path] = item.Content
	}
	for _, generated := range []string{"internal/render/testdata/golden/rendered.golden"} {
		content, ok := byPath[generated]
		if !ok {
			t.Fatalf("generated path %q is missing from refuter evidence", generated)
		}
		var summary map[string]any
		if err := json.Unmarshal([]byte(content), &summary); err != nil {
			t.Fatalf("generated path %q carries content hunks instead of a metadata summary: %v\n%s", generated, err, content)
		}
		if summary["generated"] != true || summary["content_omitted"] != true {
			t.Fatalf("generated path %q summary is not marked generated and omitted: %s", generated, content)
		}
	}
	for _, lock := range []struct{ path, marker string }{
		{"go.sum", "+new dependency line"},
		{"web/package-lock.json", "+package-lock line"},
	} {
		if !strings.Contains(byPath[lock.path], "diff --git") || !strings.Contains(byPath[lock.path], lock.marker) {
			t.Fatalf("role evidence lost dependency lock patch %q", lock.path)
		}
	}
	authored, ok := byPath["internal/auth/token.go"]
	if !ok || !strings.Contains(authored, "+func Token() string") {
		t.Fatalf("authored path lost its complete patch: %q", authored)
	}
}
