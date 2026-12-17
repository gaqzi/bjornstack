// Command multichecker runs every go/analysis guard in one pass.
package main

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/multichecker"

	bbfileheader "example.com/guards/bb-file-header/analyzer"
	"example.com/guards/bb-suite-require/bbsuiterequire"
	"example.com/guards/builders-a/builders"
	chansize "example.com/guards/chan-size/analyzer"
	cleanupnotdefer "example.com/guards/cleanup-not-defer/analyzer"
	doublenames "example.com/guards/conv-double-names/analyzer"
	errattr "example.com/guards/conv-err-attr/analyzer"
	goroutinegroups "example.com/guards/conv-goroutine-groups/analyzer"
	identitydocumented "example.com/guards/conv-identity-documented/analyzer"
	optioninterface "example.com/guards/conv-option-interface/analyzer"
	outsideinterface "example.com/guards/conv-outside-interface/analyzer"
	panicshape "example.com/guards/conv-panic-shape/analyzer"
	pointeridentity "example.com/guards/conv-pointer-identity/analyzer"
	roledirectives "example.com/guards/conv-role-directives/analyzer"
	scrubshape "example.com/guards/conv-scrub-shape/analyzer"
	testabuilders "example.com/guards/conv-test-a-builders/analyzer"
	testtypemethod "example.com/guards/conv-test-type-method/analyzer"
	testwrites "example.com/guards/conv-test-writes/analyzer"
	timeunitnames "example.com/guards/conv-time-unit-names/analyzer"
	xxxcontext "example.com/guards/conv-xxx-context/analyzer"
	"example.com/guards/ctx-keys/ctxkeys"
	deferclosewritten "example.com/guards/defer-close-written/analyzer"
	enumstart "example.com/guards/enum-start/analyzer"
	errpointer "example.com/guards/err-pointer/analyzer"
	"example.com/guards/flag-names/flagnames"
	mocktestt "example.com/guards/mock-test-t/analyzer"
	notestlogic "example.com/guards/no-test-logic/analyzer"
	protocompare "example.com/guards/proto-compare/analyzer"
	requireintests "example.com/guards/require-in-tests/analyzer"
	"example.com/guards/ruleguard/errwrap"
	tscope "example.com/guards/t-scope/analyzer"
	testnames "example.com/guards/test-names/analyzer"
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
	return append(list, testabuilders.All...)
}

func main() {
	multichecker.Main(analyzers()...)
}
