// Command bs-guards-go runs the bjornstack Go guards. Its first
// argument picks a mode: check runs every guard that does not run the tests
// again, ci runs those and then tz-matrix and shuffle, agreed-deviation
// checks that each nolint deviation names an agreement, and -version prints
// the version. -help, --help, -h or no arguments print the usage, and help
// prints it ahead of the multichecker's own help. With any other
// arguments it is a multichecker over every guard.
package main

import (
	"os"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"

	bbfileheader "github.com/gaqzi/bjornstack/guards/go/bb-file-header/analyzer"
	"github.com/gaqzi/bjornstack/guards/go/bb-suite-require/bbsuiterequire"
	"github.com/gaqzi/bjornstack/guards/go/builders-a/builders"
	chansize "github.com/gaqzi/bjornstack/guards/go/chan-size/analyzer"
	cleanupnotdefer "github.com/gaqzi/bjornstack/guards/go/cleanup-not-defer/analyzer"
	doublenames "github.com/gaqzi/bjornstack/guards/go/conv-double-names/analyzer"
	errattr "github.com/gaqzi/bjornstack/guards/go/conv-err-attr/analyzer"
	goroutinegroups "github.com/gaqzi/bjornstack/guards/go/conv-goroutine-groups/analyzer"
	identitydocumented "github.com/gaqzi/bjornstack/guards/go/conv-identity-documented/analyzer"
	optioninterface "github.com/gaqzi/bjornstack/guards/go/conv-option-interface/analyzer"
	outsideinterface "github.com/gaqzi/bjornstack/guards/go/conv-outside-interface/analyzer"
	panicshape "github.com/gaqzi/bjornstack/guards/go/conv-panic-shape/analyzer"
	pointeridentity "github.com/gaqzi/bjornstack/guards/go/conv-pointer-identity/analyzer"
	roledirectives "github.com/gaqzi/bjornstack/guards/go/conv-role-directives/analyzer"
	scrubshape "github.com/gaqzi/bjornstack/guards/go/conv-scrub-shape/analyzer"
	testabuilders "github.com/gaqzi/bjornstack/guards/go/conv-test-a-builders/analyzer"
	testtypemethod "github.com/gaqzi/bjornstack/guards/go/conv-test-type-method/analyzer"
	testwrites "github.com/gaqzi/bjornstack/guards/go/conv-test-writes/analyzer"
	timeunitnames "github.com/gaqzi/bjornstack/guards/go/conv-time-unit-names/analyzer"
	xxxcontext "github.com/gaqzi/bjornstack/guards/go/conv-xxx-context/analyzer"
	"github.com/gaqzi/bjornstack/guards/go/ctx-keys/ctxkeys"
	deferclosewritten "github.com/gaqzi/bjornstack/guards/go/defer-close-written/analyzer"
	enumstart "github.com/gaqzi/bjornstack/guards/go/enum-start/analyzer"
	errpointer "github.com/gaqzi/bjornstack/guards/go/err-pointer/analyzer"
	"github.com/gaqzi/bjornstack/guards/go/flag-names/flagnames"
	mocktestt "github.com/gaqzi/bjornstack/guards/go/mock-test-t/analyzer"
	notestlogic "github.com/gaqzi/bjornstack/guards/go/no-test-logic/analyzer"
	protocompare "github.com/gaqzi/bjornstack/guards/go/proto-compare/analyzer"
	requireintests "github.com/gaqzi/bjornstack/guards/go/require-in-tests/analyzer"
	"github.com/gaqzi/bjornstack/guards/go/ruleguard/errwrap"
	tscope "github.com/gaqzi/bjornstack/guards/go/t-scope/analyzer"
	testnames "github.com/gaqzi/bjornstack/guards/go/test-names/analyzer"
)

func analyzers() []*analysis.Analyzer {
	list := []*analysis.Analyzer{
		bbfileheader.Analyzer,
		bbsuiterequire.Analyzer,
		builders.Analyzer,
		chansize.Analyzer,
		cleanupnotdefer.Analyzer,
		doublenames.Analyzer,
		errattr.Analyzer,
		goroutinegroups.Analyzer,
		identitydocumented.Analyzer,
		optioninterface.Analyzer,
		outsideinterface.IfaceConsumer,
		panicshape.Analyzer,
		pointeridentity.Analyzer,
		scrubshape.Analyzer,
		testtypemethod.Analyzer,
		testwrites.Analyzer,
		timeunitnames.Analyzer,
		xxxcontext.Analyzer,
		ctxkeys.Analyzer,
		deferclosewritten.Analyzer,
		enumstart.Analyzer,
		errpointer.Analyzer,
		flagnames.Analyzer,
		mocktestt.Analyzer,
		notestlogic.Analyzer,
		protocompare.Analyzer,
		requireintests.Analyzer,
		errwrap.Analyzer,
		tscope.Analyzer,
		testnames.Analyzer,
	}
	list = append(list, roledirectives.All...)
	list = append(list, testabuilders.All...)
	for i, a := range list {
		list[i] = withNolint(a)
	}
	return list
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "check" {
		os.Exit(runCheck(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "ci" {
		os.Exit(runCI(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "agreed-deviation" {
		os.Exit(runAgreedDeviation(os.Args[2:], os.Stdout, os.Stderr))
	}
	if len(os.Args) > 1 && os.Args[1] == "-version" {
		os.Exit(runVersion(os.Stdout))
	}
	if code, done := runUsage(os.Args[1:], os.Stdout, os.Stderr); done {
		os.Exit(code)
	}
	multichecker.Main(analyzers()...)
}
