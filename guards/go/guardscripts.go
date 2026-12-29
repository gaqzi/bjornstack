// Package guardscripts holds the script guards that bs-guards-go check
// and ci embed and run with sh, and the module files they build deadcode
// from.
package guardscripts

import "embed"

// Scripts is the check.sh of each script guard that check and ci run,
// under its path in this module.
//
//go:embed tz-matrix/check.sh cmd-layout/check.sh test-sections/check.sh goleak-present/check.sh conv-cover-script/check.sh conv-flag-registry/check.sh conv-test-scope/check.sh conv-external-tests/check.sh
var Scripts embed.FS

// Module is the go.mod and go.sum of this module. deadcode is built in a
// copy of them, at the versions this module pins: the go.sum of a project
// that installs the guards lacks lines that build needs.
//
//go:embed go.mod go.sum
var Module embed.FS
