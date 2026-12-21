#!/bin/sh
# analysis-findings-test.sh: contract test of analysis-findings, which
# turns the multichecker's -json output (stdin) into one finding line
# per diagnostic and one "analyzer error" line per error entry.
#
# Usage: analysis-findings-test.sh
# Exit:  0 when every case passes, 1 when any fails.

set -u

here=$(cd "$(dirname "$0")" && pwd)
data="$here/testdata-analysis-findings"
helper="$here/analysis-findings"
status=0

# run <fixture>: run the helper on a fixture with root /root; sets
# got (sorted stdout) and code.
run() {
	got=$("$helper" /root <"$data/$1" 2>/dev/null | sort)
	code=$(
		"$helper" /root <"$data/$1" >/dev/null 2>&1
		echo $?
	)
}

# expect <name> <want-code> <want-stdout>
expect() {
	name=$1 wantcode=$2 want=$3
	if [ "$code" -eq "$wantcode" ] && [ "$got" = "$want" ]; then
		echo "ok $name"
	else
		echo "FAIL $name: exit $code (want $wantcode), stdout:"
		echo "$got"
		echo "want:"
		echo "$want"
		status=1
	fi
}

run diagnostics.json
expect "diagnostics only print one line each and exit 0" 0 "chan-size chansize: chan-size/bad/pool.go:19:12: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)
chan-size chansize: chan-size/bad/pool.go:20:12: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)
chan-size goroutinegroups: chan-size/bad/pool.go:23:3: bare go statement: start the goroutine with a sync.WaitGroup or errgroup.Group Go and Wait for it (v-goroutine-groups)"

run with-error.json
expect "error entries print an analyzer error line and exit 1" 1 "analyzer error: github.com/gaqzi/bjornstack/guards/go/chan-size/bad goroutinegroups: analysis failed: internal error
analyzer error: github.com/gaqzi/bjornstack/guards/go/ctx-keys/bad ctxkeys: failed prerequisites: [inspect]
chan-size chansize: chan-size/bad/pool.go:19:12: channel buffer is not 0 or 1: add a comment on how the size was chosen and what writers do when it is full (chan-size)"

exit "$status"
