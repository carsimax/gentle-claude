// Command gentle-ai is the deprecated compatibility name of gentle-claude.
// It runs the exact same entrypoint so existing scripts and hooks that call
// `gentle-ai` keep working. New installs should call `gentle-claude`.
package main

import (
	"fmt"
	"os"

	"github.com/carsimax/gentle-claude/v5/internal/app"
)

// version is set by GoReleaser via ldflags at build time.
var version = "dev"

func main() {
	app.Version = app.ResolveVersion(version)

	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
