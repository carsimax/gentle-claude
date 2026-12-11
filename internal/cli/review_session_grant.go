package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/carsimax/gentle-claude/v5/internal/components/filemerge"
	"github.com/carsimax/gentle-claude/v5/internal/reviewtransaction"
)

// reviewSessionGrantSchema identifies the per-session grant record. The grant
// only remembers that the human chose "review and don't ask again this
// session" for the listed repositories; it never approves a result, never
// changes the RDD mode, and never authorizes delivery.
const reviewSessionGrantSchema = "gentle-ai.review-session-grant/v1"

// reviewSessionGrantAnswer is the consent answer token that records the grant.
const reviewSessionGrantAnswer = "granted-session"

// reviewSessionGrantRecord is the on-disk state for one Claude Code session.
type reviewSessionGrantRecord struct {
	Schema string `json:"schema"`
	// ClaudePID is the Claude Code process that owned the session when the
	// grant was recorded; SessionStart pruning uses it to drop records of
	// sessions that are gone. Zero means unknown, so the record is kept.
	ClaudePID int `json:"claude_pid,omitempty"`
	// GitCommonDirs are the canonical git common directories (one per
	// repository) the human granted in this session.
	GitCommonDirs []string `json:"git_common_dirs"`
}

// reviewSessionGrantPath is the per-session grant file path for sessionID.
func reviewSessionGrantPath(home, sessionID string) string {
	return filepath.Join(home, ".gentle-ai", "review-session-grant", "v1", sessionID+".json")
}

// currentClaudeReviewSessionID reports the Claude Code session id of this
// process. It is false when the id is absent or not a safe file name.
func currentClaudeReviewSessionID() (string, bool) {
	sessionID := strings.TrimSpace(os.Getenv("CLAUDE_CODE_SESSION_ID"))
	if !reviewStopHookSessionIDPattern.MatchString(sessionID) {
		return "", false
	}
	return sessionID, true
}

// reviewSessionGrantEligibleAgent reports whether runtimeAgent can use the
// session grant. Only an explicitly declared claude-code runtime is eligible;
// an undeclared runtime keeps today's two-choice envelope.
func reviewSessionGrantEligibleAgent(runtimeAgent string) bool {
	return strings.TrimSpace(runtimeAgent) == "claude-code"
}

// reviewSessionGrantSession returns the session id when the session grant is
// available for runtimeAgent in this process.
func reviewSessionGrantSession(runtimeAgent string) (string, bool) {
	if !reviewSessionGrantEligibleAgent(runtimeAgent) {
		return "", false
	}
	return currentClaudeReviewSessionID()
}

// reviewSessionGrantGitCommonDir resolves the canonical repository identity a
// grant is keyed on.
func reviewSessionGrantGitCommonDir(ctx context.Context, repo string) (string, error) {
	lease, err := reviewtransaction.OpenRepositoryIdentityLease(ctx, repo)
	if err != nil {
		return "", err
	}
	return lease.Identity().GitCommonDir, nil
}

// readReviewSessionGrant reads one grant record. A missing or corrupt file
// reports ok false with no error: replacing it is safe because the grant is a
// convenience, never authority.
func readReviewSessionGrant(path string) (record reviewSessionGrantRecord, ok bool, err error) {
	existing, readErr := os.ReadFile(path)
	if readErr != nil {
		if errors.Is(readErr, os.ErrNotExist) {
			return reviewSessionGrantRecord{}, false, nil
		}
		return reviewSessionGrantRecord{}, false, readErr
	}
	if json.Unmarshal(existing, &record) != nil || record.Schema != reviewSessionGrantSchema {
		return reviewSessionGrantRecord{}, false, nil
	}
	return record, true, nil
}

// recordReviewSessionGrant adds gitCommonDir to sessionID's grant record,
// storing CLAUDE_PID when present. An invalid session id or empty directory is
// a refusal, never a write under an unsafe name.
func recordReviewSessionGrant(sessionID, gitCommonDir string) error {
	if !reviewStopHookSessionIDPattern.MatchString(sessionID) || strings.TrimSpace(gitCommonDir) == "" {
		return errors.New("a session grant needs a valid session id and repository identity") // refusal:by-design world-action: callers validate the session id and repository first; the exit is a code fix, not a command
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("resolve user home directory: %w", err)
	}
	path := reviewSessionGrantPath(home, sessionID)
	record, _, err := readReviewSessionGrant(path)
	if err != nil {
		return err
	}
	record.Schema = reviewSessionGrantSchema
	if pid, convErr := strconv.Atoi(strings.TrimSpace(os.Getenv("CLAUDE_PID"))); convErr == nil && pid > 0 {
		record.ClaudePID = pid
	}
	if !slices.Contains(record.GitCommonDirs, gitCommonDir) {
		record.GitCommonDirs = append(record.GitCommonDirs, gitCommonDir)
		slices.Sort(record.GitCommonDirs)
	}
	return writeReviewSessionGrant(path, record)
}

func writeReviewSessionGrant(path string, record reviewSessionGrantRecord) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	payload, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = filemerge.WriteFileAtomic(path, payload, 0o600)
	return err
}

// hasReviewSessionGrant reports whether sessionID holds a grant for
// gitCommonDir. Any read problem means no grant: the question is asked again.
func hasReviewSessionGrant(home, sessionID, gitCommonDir string) bool {
	if !reviewStopHookSessionIDPattern.MatchString(sessionID) || strings.TrimSpace(gitCommonDir) == "" {
		return false
	}
	record, ok, err := readReviewSessionGrant(reviewSessionGrantPath(home, sessionID))
	return err == nil && ok && slices.Contains(record.GitCommonDirs, gitCommonDir)
}

// removeReviewSessionGrant deletes sessionID's whole grant record. A missing
// record is not an error.
func removeReviewSessionGrant(home, sessionID string) error {
	if !reviewStopHookSessionIDPattern.MatchString(sessionID) {
		return nil
	}
	if err := os.Remove(reviewSessionGrantPath(home, sessionID)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// forgetReviewSessionGrant removes only gitCommonDir from sessionID's record
// (deleting the record when it becomes empty) and reports whether a grant was
// removed.
func forgetReviewSessionGrant(home, sessionID, gitCommonDir string) (bool, error) {
	if !reviewStopHookSessionIDPattern.MatchString(sessionID) {
		return false, nil
	}
	path := reviewSessionGrantPath(home, sessionID)
	record, ok, err := readReviewSessionGrant(path)
	if err != nil || !ok || !slices.Contains(record.GitCommonDirs, gitCommonDir) {
		return false, err
	}
	record.GitCommonDirs = slices.DeleteFunc(slices.Clone(record.GitCommonDirs), func(dir string) bool { return dir == gitCommonDir })
	if len(record.GitCommonDirs) == 0 {
		return true, removeReviewSessionGrant(home, sessionID)
	}
	return true, writeReviewSessionGrant(path, record)
}

// pruneReviewSessionGrants removes records of sessions other than
// keepSessionID whose recorded Claude PID is no longer alive. Records without
// a PID, and every record on Windows, are kept.
func pruneReviewSessionGrants(home, keepSessionID string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	directory := filepath.Dir(reviewSessionGrantPath(home, "x"))
	entries, err := os.ReadDir(directory)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	var firstErr error
	for _, entry := range entries {
		name := entry.Name()
		sessionID := strings.TrimSuffix(name, ".json")
		if entry.IsDir() || sessionID == name || sessionID == keepSessionID || !reviewStopHookSessionIDPattern.MatchString(sessionID) {
			continue
		}
		record, ok, readErr := readReviewSessionGrant(filepath.Join(directory, name))
		if readErr != nil || !ok || record.ClaudePID <= 0 || reviewSessionGrantProcessAlive(record.ClaudePID) {
			continue
		}
		if removeErr := removeReviewSessionGrant(home, sessionID); removeErr != nil && firstErr == nil {
			firstErr = removeErr
		}
	}
	return firstErr
}

// reviewSessionGrantProcessAlive probes pid with signal 0. A permission error
// still means the process exists.
func reviewSessionGrantProcessAlive(pid int) bool {
	process, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = process.Signal(syscall.Signal(0))
	return err == nil || errors.Is(err, syscall.EPERM)
}

// reviewSessionGrantAllows reports whether the current Claude Code session
// already holds a grant for the repository at repo. Every failure (no session,
// unreadable home, unresolved repository, absent or corrupt record) is "no
// grant", so the question is asked again.
func reviewSessionGrantAllows(ctx context.Context, repo, runtimeAgent string) bool {
	sessionID, ok := reviewSessionGrantSession(runtimeAgent)
	if !ok {
		return false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return false
	}
	gitCommonDir, err := reviewSessionGrantGitCommonDir(ctx, repo)
	if err != nil {
		return false
	}
	return hasReviewSessionGrant(home, sessionID, gitCommonDir)
}

// rememberReviewSessionGrant stores the grant after a confirmed start. A write
// failure never fails the review: it prints one warning to the console stream
// and the next candidate simply asks again.
func rememberReviewSessionGrant(ctx context.Context, repo, runtimeAgent string, warn io.Writer) {
	sessionID, ok := reviewSessionGrantSession(runtimeAgent)
	if !ok {
		return
	}
	gitCommonDir, err := reviewSessionGrantGitCommonDir(ctx, repo)
	if err == nil {
		err = recordReviewSessionGrant(sessionID, gitCommonDir)
	}
	if err != nil && warn != nil {
		_, _ = fmt.Fprintf(warn, "Gentle AI could not remember the session grant (%v); later candidates will ask again.\n", err)
	}
}
