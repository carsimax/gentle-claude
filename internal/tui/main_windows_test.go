//go:build windows

package tui

import (
	"os"
	"testing"

	"github.com/gentleman-programming/gentle-ai/v5/internal/testsupport/windowsrunner"
)

// windowsrunner owns new objects by the user SID and expands the 8.3 temp
// alias (the elevated GitHub runner otherwise yields "foreign Windows owner"
// refusals). Product code is unchanged.
func TestMain(m *testing.M) {
	windowsrunner.Prepare("tui")
	os.Exit(m.Run())
}
