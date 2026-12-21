package main

import (
	"fmt"
	"io"
	"runtime/debug"
)

const revisionLength = 12

var readBuildInfo = debug.ReadBuildInfo

// versionLine describes the build: the module version when it was installed
// at one, otherwise "devel" with the short VCS revision and a "+dirty" mark
// when the tree had changes. A nil info is a devel build.
func versionLine(info *debug.BuildInfo) string {
	if info == nil {
		return "bs-guards-go devel"
	}
	if v := info.Main.Version; v != "" && v != "(devel)" {
		return "bs-guards-go " + v
	}
	var revision string
	var modified bool
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value == "true"
		}
	}
	if revision == "" {
		return "bs-guards-go devel"
	}
	if len(revision) > revisionLength {
		revision = revision[:revisionLength]
	}
	if modified {
		revision += "+dirty"
	}
	return "bs-guards-go devel " + revision
}

// runVersion writes the version line to stdout and returns the exit code.
func runVersion(stdout io.Writer) int {
	info, _ := readBuildInfo()
	fmt.Fprintln(stdout, versionLine(info))
	return 0
}
