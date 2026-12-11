package recoverytrace

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/assets"
)

const assetRowPrefix = "internal/assets/"

// TestRecoveryRowsNameNoRetiredAdapterAssets keeps the row table from naming
// per-runtime asset trees that were deleted when the fork became Claude-only.
func TestRecoveryRowsNameNoRetiredAdapterAssets(t *testing.T) {
	retired := []string{
		"antigravity", "codex", "cursor", "gemini", "hermes", "kimi",
		"kiro", "opencode", "qwen", "windsurf", "pi",
	}
	for _, row := range RecoveryRows() {
		for _, name := range retired {
			if strings.HasPrefix(row.Path, assetRowPrefix+name+"/") {
				t.Errorf("row path %q names retired adapter %q", row.Path, name)
			}
		}
	}
}

// TestRecoveryRowAssetPathsExistInEmbeddedTree asserts every row that names an
// installed asset file points at a file that still exists.
func TestRecoveryRowAssetPathsExistInEmbeddedTree(t *testing.T) {
	for _, row := range RecoveryRows() {
		rest, ok := strings.CutPrefix(row.Path, assetRowPrefix)
		// Go sources in the assets package are tests, not embedded assets.
		if !ok || strings.HasSuffix(rest, ".go") {
			continue
		}
		if _, err := fs.Stat(assets.FS, rest); err != nil {
			t.Errorf("row path %q does not exist in the embedded asset tree: %v", row.Path, err)
		}
	}
}
