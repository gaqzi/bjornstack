// Package guardscripts holds the script guards that bs-guards-go ci
// embeds and runs with sh.
package guardscripts

import "embed"

// Scripts is the check.sh of each script guard that ci runs, under its
// path in this module.
//
//go:embed tz-matrix/check.sh cmd-layout/check.sh test-sections/check.sh goleak-present/check.sh conv-cover-script/check.sh conv-flag-registry/check.sh conv-test-scope/check.sh conv-external-tests/check.sh
var Scripts embed.FS
