package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/ro-56/taskr/cmd"
)

// version is set at link time for release builds.
var version = "dev"

func main() {
	moduleVersion := ""
	if info, ok := debug.ReadBuildInfo(); ok {
		moduleVersion = info.Main.Version
	}
	cmd.SetVersion(resolveVersion(version, moduleVersion))
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// resolveVersion prefers the link-time version. Without one, it falls back to
// the module version Go records in the binary, which is what identifies a
// `go install` build.
func resolveVersion(linked, module string) string {
	if linked != "dev" || module == "" || module == "(devel)" {
		return linked
	}
	return strings.TrimPrefix(module, "v")
}
