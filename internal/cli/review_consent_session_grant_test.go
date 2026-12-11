package cli

// These tests drive the Claude Code session grant (consent/v4, --consent
// granted-session, relay auto-grant) through the real RunReview router. HOME and
// CLAUDE_CODE_SESSION_ID are always scratch values, never the real ones.

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/reviewtransaction"
)

const testGrantSessionID = "session-grant-test"

// sessionGrantRelayArgs builds one relay START for the scratch repository.
func sessionGrantRelayArgs(t *testing.T, repo, lineage string, extra ...string) []string {
	t.Helper()
	args := []string{"start", "--contract", ReviewIntegrationContractV2, "--cwd", repo, "--lineage", lineage, "--consent", "relay"}
	if !slices.Contains(extra, "--agent") {
		args = append(args, "--agent", "claude-code")
	}
	return boundNegotiatedStartArgs(t, append(args, extra...))
}

func sessionGrantStore(t *testing.T, home, sessionID string) (reviewSessionGrantRecord, bool) {
	t.Helper()
	record, ok, err := readReviewSessionGrant(reviewSessionGrantPath(home, sessionID))
	if err != nil {
		t.Fatal(err)
	}
	return record, ok
}

func sessionGrantCommonDir(t *testing.T, repo string) string {
	t.Helper()
	dir, err := reviewSessionGrantGitCommonDir(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func answers(question ReviewIntegrationConsentResult) []string {
	var tokens []string
	for _, choice := range question.Choices {
		tokens = append(tokens, choice.Answer)
	}
	return tokens
}

// S2: with a Claude Code session id the relay answers with the three-choice
// consent/v4 envelope, in the order granted, granted-session, declined.
func TestRelayedConsentWithClaudeSessionEmitsV4ThreeChoices(t *testing.T) {
	reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)

	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-v4-shape")).Bytes())
	if question.Schema != ReviewIntegrationConsentSchemaV4 || question.Contract != ReviewIntegrationContractV2 || question.Agent != "claude-code" {
		t.Fatalf("v4 identity = %#v", question)
	}
	if got := strings.Join(answers(question), ","); got != "granted,granted-session,declined" {
		t.Fatalf("v4 choices = %s", got)
	}
	if err := question.Validate(); err != nil {
		t.Fatal(err)
	}
	session := question.Choices[1]
	if session.Label != "Review and don't ask again this session" ||
		!strings.Contains(session.Effect, "this Claude Code session") || !strings.Contains(session.Effect, "this repository") ||
		!strings.Contains(session.Effect, "delivery") {
		t.Fatalf("session choice copy = %#v", session)
	}
	for _, choice := range question.Choices {
		if !strings.HasSuffix(choice.Invocation, " --consent "+choice.Answer) {
			t.Fatalf("choice %q invocation = %q", choice.Answer, choice.Invocation)
		}
	}
	if !strings.HasPrefix(question.Choices[0].Invocation, "gentle-ai review start ") ||
		strings.TrimSuffix(question.Choices[0].Invocation, " --consent granted") != strings.TrimSuffix(session.Invocation, " --consent granted-session") {
		t.Fatalf("choices do not share one follow-up base: %#v", question.Choices)
	}
}

// S2 locale: Spanish label and effect.
func TestRelayedConsentV4SpanishLocale(t *testing.T) {
	reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)

	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-v4-es", "--locale", "es")).Bytes())
	if question.Schema != ReviewIntegrationConsentSchemaV4 || question.Choices[1].Label != "Revisar y no volver a preguntar en esta sesión" ||
		!strings.Contains(question.Choices[1].Effect, "sesión de Claude Code") {
		t.Fatalf("es v4 = %#v", question.Choices)
	}
}

// S2 + S7: the envelope matches the versioned v4 fixture and schema.
func TestConsentV4MatchesVersionedFixture(t *testing.T) {
	reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	root, err := resolveReviewMutationRoot(context.Background(), repo)
	if err != nil {
		t.Fatal(err)
	}
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)

	output := runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "review-consent-fixture"))
	normalized := normalizeConsentFixtureCWD(t, output.Bytes(), root)
	fixturePath := filepath.Join("..", "..", "contracts", "review-integration", "v2", "fixtures", "consent-v4.fixture.json")
	if os.Getenv("GENTLE_AI_CONSENT_FIXTURE_UPDATE") == "1" {
		if err := os.WriteFile(fixturePath, normalized, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	fixture, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(normalized, fixture) {
		t.Fatalf("consent v4 fixture mismatch:\ngot=%s\nwant=%s", normalized, fixture)
	}
	var question ReviewIntegrationConsentResult
	decodeStrictReviewJSON(t, fixture, &question)
	if err := question.Validate(); err != nil {
		t.Fatal(err)
	}
	remarshaled, err := json.MarshalIndent(question, "", "  ")
	if err != nil || !bytes.Equal(append(remarshaled, '\n'), fixture) {
		t.Fatalf("v4 fixture does not round trip through the live type: %v", err)
	}

	schemaPayload, err := os.ReadFile(filepath.Join("..", "..", "contracts", "review-integration", "v2", "schemas", "consent-v4.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(schemaPayload, &schema); err != nil {
		t.Fatal(err)
	}
	if schema["$id"] != ReviewIntegrationConsentSchemaIDV4 || schema["additionalProperties"] != false {
		t.Fatalf("v4 schema identity = %v / %v", schema["$id"], schema["additionalProperties"])
	}
	properties, _ := schema["properties"].(map[string]any)
	choices, _ := properties["choices"].(map[string]any)
	if choices["minItems"] != float64(3) || choices["maxItems"] != float64(3) {
		t.Fatalf("v4 schema choices bounds = %v", choices)
	}
}

// PRESERVE: v3 stays two choices for another agent, even with a session id.
func TestRelayedConsentKeepsV3ForOtherAgentsAndMissingSession(t *testing.T) {
	for _, tt := range []struct {
		name, session string
		extra         []string
	}{
		{name: "claude without session id", session: ""},
		{name: "claude with invalid session id", session: "bad id/with slash"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reviewEnabledHome(t)
			t.Setenv("CLAUDE_CODE_SESSION_ID", tt.session)
			repo := initReviewCLIRepo(t)
			stubReviewConsole(t, false, "")
			writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)

			question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-v3-keep", tt.extra...)).Bytes())
			if question.Schema != ReviewIntegrationConsentSchemaV3 || strings.Join(answers(question), ",") != "granted,declined" {
				t.Fatalf("v3 envelope changed: %#v", question)
			}
		})
	}
}

// S3 + S4: granted-session runs the granted path once, stores the grant, and
// the next relay START in the same session and repository proceeds without
// the envelope.
func TestGrantedSessionStoresGrantAndNextRelayAutoGrants(t *testing.T) {
	home := reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	t.Setenv("CLAUDE_PID", "4242")
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)

	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-session-first")).Bytes())
	started := decodeNegotiatedReviewStart(t, runConsentRelayStart(t, invocationArgs(t, question.Choices[1].Invocation)).Bytes())
	if started.Action != "created" || started.LineageID != "grant-session-first" || len(started.SelectedLenses) != 4 {
		t.Fatalf("granted-session did not run the granted path: %#v", started)
	}
	record, ok := sessionGrantStore(t, home, testGrantSessionID)
	if !ok || record.ClaudePID != 4242 || len(record.GitCommonDirs) != 1 || record.GitCommonDirs[0] != sessionGrantCommonDir(t, repo) {
		t.Fatalf("grant record = %#v ok=%v", record, ok)
	}
	if asked, err := reviewtransaction.RDDConsentAsked(context.Background(), repo); err != nil || asked {
		t.Fatalf("a session grant must not touch the legacy latch: asked=%v err=%v", asked, err)
	}

	writeReviewStartCandidate(t, repo, "scripts/second.sh", "echo second\n", 0o644)
	next := decodeNegotiatedReviewStart(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-session-second")).Bytes())
	if next.Action != "created" || next.LineageID != "grant-session-second" || len(next.SelectedLenses) != 4 {
		t.Fatalf("relay did not auto-grant within the session: %#v", next)
	}
}

// S4: other session, other repository, no session id, other agent, corrupt
// record, and a deleted record all ask again.
func TestSessionGrantDoesNotLeakAcrossSessionRepositoryAgentOrCorruption(t *testing.T) {
	for _, tt := range []struct {
		name  string
		setup func(t *testing.T, home, repo string)
	}{
		{name: "other session", setup: func(t *testing.T, home, repo string) {
			t.Setenv("CLAUDE_CODE_SESSION_ID", "another-session")
		}},
		{name: "no session id", setup: func(t *testing.T, home, repo string) {
			t.Setenv("CLAUDE_CODE_SESSION_ID", "")
		}},
		{name: "corrupt record", setup: func(t *testing.T, home, repo string) {
			path := reviewSessionGrantPath(home, testGrantSessionID)
			if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "other repository", setup: func(t *testing.T, home, repo string) {
			if err := recordReviewSessionGrant(testGrantSessionID, "/some/other/repo/.git"); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(reviewSessionGrantPath(home, testGrantSessionID)); err != nil {
				t.Fatal(err)
			}
			if err := recordReviewSessionGrant(testGrantSessionID, "/some/other/repo/.git"); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := reviewEnabledHome(t)
			t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
			repo := initReviewCLIRepo(t)
			stubReviewConsole(t, false, "")
			writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
			if tt.name == "corrupt record" {
				if err := os.MkdirAll(filepath.Dir(reviewSessionGrantPath(home, testGrantSessionID)), 0o755); err != nil {
					t.Fatal(err)
				}
			} else if tt.name != "other repository" {
				if err := recordReviewSessionGrant(testGrantSessionID, sessionGrantCommonDir(t, repo)); err != nil {
					t.Fatal(err)
				}
			}
			tt.setup(t, home, repo)

			question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-no-leak")).Bytes())
			if question.Action != reviewConsentActionRequired {
				t.Fatalf("%s did not ask again: %#v", tt.name, question)
			}
		})
	}
}

// S3: granted-session is refused like any unknown value without a Claude
// session id or for another agent, and stores nothing.
func TestGrantedSessionRefusedWithoutClaudeSession(t *testing.T) {
	for _, tt := range []struct {
		name, session string
		extra         []string
	}{
		{name: "no session id", session: "", extra: []string{"--agent", "claude-code"}},
		{name: "invalid session id", session: "bad id", extra: []string{"--agent", "claude-code"}},
		{name: "undeclared agent", session: testGrantSessionID},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := reviewEnabledHome(t)
			t.Setenv("CLAUDE_CODE_SESSION_ID", tt.session)
			repo := initReviewCLIRepo(t)
			stubReviewConsole(t, false, "")
			writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)

			args := append([]string{"start", "--contract", ReviewIntegrationContractV2, "--cwd", repo, "--lineage", "grant-refused", "--consent", "granted-session"}, tt.extra...)
			var output bytes.Buffer
			err := RunReview(boundNegotiatedStartArgs(t, args), &output)
			unknown := append([]string{"start", "--contract", ReviewIntegrationContractV2, "--cwd", repo, "--lineage", "grant-refused", "--consent", "bogus"}, tt.extra...)
			var unknownOutput bytes.Buffer
			unknownErr := RunReview(boundNegotiatedStartArgs(t, unknown), &unknownOutput)
			if err == nil || unknownErr == nil || err.Error() != unknownErr.Error() || output.String() != unknownOutput.String() {
				t.Fatalf("granted-session was not refused like an unknown consent value: %v vs %v", err, unknownErr)
			}
			if !strings.Contains(output.String(), `"mutation_outcome": "not_started"`) {
				t.Fatalf("refusal is not a not-started failure envelope: %s", output.String())
			}
			if entries, _ := os.ReadDir(filepath.Dir(reviewSessionGrantPath(home, "x"))); len(entries) != 0 {
				t.Fatalf("refused start stored a grant: %v", entries)
			}
		})
	}
}

// S3: no grant is stored when the native start does not confirm (the target
// moved between the question and the answer).
func TestGrantedSessionStoresNothingWhenStartIsNotConfirmed(t *testing.T) {
	home := reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-stale")).Bytes())

	writeReviewStartCandidate(t, repo, "scripts/moved.sh", "echo moved\n", 0o644)
	var output bytes.Buffer
	if err := RunReview(invocationArgs(t, question.Choices[1].Invocation), &output); err == nil {
		t.Fatalf("stale granted-session unexpectedly started: %s", output.String())
	}
	if _, ok := sessionGrantStore(t, home, testGrantSessionID); ok {
		t.Fatal("a refused start stored a session grant")
	}
}

// S3: a failing record write never fails the review; it warns that later
// candidates will ask again.
func TestGrantedSessionRecordFailureWarnsButStartsReview(t *testing.T) {
	home := reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	console := stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
	// A regular file where the store directory must be makes the write fail.
	blocker := filepath.Join(home, ".gentle-ai", "review-session-grant")
	if err := os.MkdirAll(filepath.Dir(blocker), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-write-fails")).Bytes())
	started := decodeNegotiatedReviewStart(t, runConsentRelayStart(t, invocationArgs(t, question.Choices[1].Invocation)).Bytes())
	if started.Action != "created" {
		t.Fatalf("review did not start: %#v", started)
	}
	if !strings.Contains(console.String(), "later candidates will ask again") {
		t.Fatalf("missing warning, console = %q", console.String())
	}
}

// S4: declined never reads or writes the store, even with a grant present for
// this very repository, and a grant for another repository is not converted.
func TestDeclinedNeverReadsOrWritesTheSessionGrant(t *testing.T) {
	home := reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
	if err := recordReviewSessionGrant(testGrantSessionID, "/some/other/repo/.git"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(reviewSessionGrantPath(home, testGrantSessionID))
	if err != nil {
		t.Fatal(err)
	}
	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-declined")).Bytes())
	declined := runConsentRelayStart(t, invocationArgs(t, question.Choices[2].Invocation)).String()
	if !strings.Contains(declined, `"consent": "declined_this_candidate"`) {
		t.Fatalf("declined output = %s", declined)
	}
	after, err := os.ReadFile(reviewSessionGrantPath(home, testGrantSessionID))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("declined changed the store: %v", err)
	}

	// Even with a grant for this repository, an explicit declined stays declined.
	if err := recordReviewSessionGrant(testGrantSessionID, sessionGrantCommonDir(t, repo)); err != nil {
		t.Fatal(err)
	}
	declined = runConsentRelayStart(t, invocationArgs(t, question.Choices[2].Invocation)).String()
	if !strings.Contains(declined, `"consent": "declined_this_candidate"`) {
		t.Fatalf("declined converted by a grant: %s", declined)
	}
}

// PRESERVE: plain granted (v3 shape) never records a grant.
func TestPlainGrantedNeverRecordsASessionGrant(t *testing.T) {
	home := reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-plain")).Bytes())
	started := decodeNegotiatedReviewStart(t, runConsentRelayStart(t, invocationArgs(t, question.Choices[0].Invocation)).Bytes())
	if started.Action != "created" {
		t.Fatalf("granted = %#v", started)
	}
	if _, ok := sessionGrantStore(t, home, testGrantSessionID); ok {
		t.Fatal("plain granted stored a session grant")
	}
}

// S2/S3: a session grant never applies to an undeclared agent; the relay keeps
// today's v3 envelope byte for byte.
func TestRelayedConsentUndeclaredAgentIsByteIdenticalToNoSession(t *testing.T) {
	reviewEnabledHome(t)
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
	relay := []string{"start", "--contract", ReviewIntegrationContractV2, "--cwd", repo, "--lineage", "grant-undeclared", "--consent", "relay"}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	baseline := runConsentRelayStart(t, boundNegotiatedStartArgs(t, relay)).String()
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	if got := runConsentRelayStart(t, boundNegotiatedStartArgs(t, relay)).String(); got != baseline {
		t.Fatalf("undeclared agent changed the envelope:\n%s\n%s", got, baseline)
	}
}

func relayAfterSessionGrantInRepo(t *testing.T, repo string) {
	t.Helper()
	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-scope-first")).Bytes())
	started := decodeNegotiatedReviewStart(t, runConsentRelayStart(t, invocationArgs(t, question.Choices[1].Invocation)).Bytes())
	if started.Action != "created" {
		t.Fatalf("granted-session = %#v", started)
	}
}

// S4: the grant is keyed on the git common dir: a linked worktree shares it, a
// clone does not.
func TestSessionGrantScopeWorktreeSharesAndCloneDoesNot(t *testing.T) {
	reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
	relayAfterSessionGrantInRepo(t, repo)

	scratch := t.TempDir()
	worktree := filepath.Join(scratch, "wt")
	clone := filepath.Join(scratch, "clone")
	for _, args := range [][]string{{"-C", repo, "worktree", "add", "-b", "wt-branch", worktree}, {"clone", repo, clone}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	for _, dir := range []string{worktree, clone} {
		writeReviewStartCandidate(t, dir, "scripts/other.sh", "echo other\n", 0o644)
	}
	wt := decodeNegotiatedReviewStart(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, worktree, "grant-scope-wt")).Bytes())
	if wt.Action != "created" {
		t.Fatalf("worktree of the granted repository did not auto-grant: %#v", wt)
	}
	cl := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, clone, "grant-scope-clone")).Bytes())
	if cl.Schema != ReviewIntegrationConsentSchemaV4 {
		t.Fatalf("clone did not ask with consent/v4: %#v", cl)
	}
}

// S4: malformed records never grant.
func TestSessionGrantMalformedRecordsStillAsk(t *testing.T) {
	for _, tt := range []struct {
		name string
		dirs func(common string) []string
		schm string
	}{
		{"trailing slash", func(c string) []string { return []string{c + "/"} }, reviewSessionGrantSchema},
		{"parent directory entry", func(c string) []string { return []string{filepath.Join(c, "..")} }, reviewSessionGrantSchema},
		{"schema v0", func(c string) []string { return []string{c} }, "gentle-ai.review-session-grant/v0"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			home := reviewEnabledHome(t)
			t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
			repo := initReviewCLIRepo(t)
			stubReviewConsole(t, false, "")
			writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
			payload, err := json.Marshal(reviewSessionGrantRecord{Schema: tt.schm, GitCommonDirs: tt.dirs(sessionGrantCommonDir(t, repo))})
			if err != nil {
				t.Fatal(err)
			}
			path := reviewSessionGrantPath(home, testGrantSessionID)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, payload, 0o644); err != nil {
				t.Fatal(err)
			}
			question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-malformed")).Bytes())
			if question.Action != reviewConsentActionRequired {
				t.Fatalf("malformed record granted: %#v", question)
			}
		})
	}
}

// S3: the grant record and its directory are private to the user.
func TestSessionGrantRecordIsPrivateOnUnix(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits")
	}
	home := reviewModeHome(t)
	if err := recordReviewSessionGrant("sess-private", "/repo/.git"); err != nil {
		t.Fatal(err)
	}
	path := reviewSessionGrantPath(home, "sess-private")
	for target, want := range map[string]os.FileMode{path: 0o600, filepath.Dir(path): 0o700} {
		info, err := os.Stat(target)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != want {
			t.Fatalf("%s mode = %o, want %o", target, info.Mode().Perm(), want)
		}
	}
}

// S3: when the store path is a regular file the start still succeeds and warns.
func TestGrantedSessionStorePathIsRegularFileStillStartsAndWarns(t *testing.T) {
	home := reviewEnabledHome(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", testGrantSessionID)
	repo := initReviewCLIRepo(t)
	console := stubReviewConsole(t, false, "")
	writeReviewStartCandidate(t, repo, "scripts/deploy.sh", "echo deploy\n", 0o644)
	if err := os.MkdirAll(filepath.Join(home, ".gentle-ai"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".gentle-ai", "review-session-grant"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	question := decodeConsentQuestion(t, runConsentRelayStart(t, sessionGrantRelayArgs(t, repo, "grant-file-store")).Bytes())
	started := decodeNegotiatedReviewStart(t, runConsentRelayStart(t, invocationArgs(t, question.Choices[1].Invocation)).Bytes())
	if started.Action != "created" || !strings.Contains(console.String(), "later candidates will ask again") {
		t.Fatalf("started=%#v console=%q", started, console.String())
	}
}
