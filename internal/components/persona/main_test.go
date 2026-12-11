package persona

import (
	"os"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/testenv"
)

// TestMain neutralizes ambient agent runtime-dir overrides before any test
// runs, so config-path resolution cannot bypass the t.TempDir() home a test
// passes in.
func TestMain(m *testing.M) {
	testenv.Isolate()
	os.Exit(m.Run())
}
