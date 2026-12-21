package gen_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRun_NormalisesRunToRunNumbersInOutput(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		out  string
		want string
	}{
		{
			name: "a hex number of four or more digits becomes 0xADDR",
			out:  "@GUARD@/bad/x.go:3: at 0x00c000096168, 0xc55f90 and 0x34fd40e96dc0\n",
			want: "./bad/x.go:3: at 0xADDR, 0xADDR and 0xADDR\n",
		},
		{
			name: "a hex number of fewer than four digits stays",
			out:  "@GUARD@/bad/x.go:3: flags 0x1f\n",
			want: "./bad/x.go:3: flags 0x1f\n",
		},
		{
			name: "a hex number directly followed by a question mark becomes 0xADDR? whatever its length",
			out:  "@GUARD@/bad/x.go:3: github.com/google/go-cmp/cmp.(*state).tryOptions(0x34fd40e96dc0, {0xcb2b48?, 0xc8c8b0?}, {0xc8c8b0?, 0x1318571310c0?, 0x0?}, {0x28?, 0x1f})\n",
			want: "./bad/x.go:3: github.com/google/go-cmp/cmp.(*state).tryOptions(0xADDR, {0xADDR?, 0xADDR?}, {0xADDR?, 0xADDR?, 0xADDR?}, {0xADDR?, 0x1f})\n",
		},
		{
			name: "a stack offset is removed, not turned into an address",
			out:  "main.f(0x1)\n\t@GUARD@/bad/x.go:12 +0x1d\n",
			want: "main.f(0x1)\n\t./bad/x.go:12\n",
		},
		{
			name: "a loopback port becomes PORT",
			out:  "@GUARD@/bad/x.go:3: listening on 127.0.0.1:34015\n",
			want: "./bad/x.go:3: listening on 127.0.0.1:PORT\n",
		},
		{
			name: "a loopback port inside a dial error becomes PORT",
			out:  "@GUARD@/bad/x.go:3: dial tcp 127.0.0.1:34015: connect: connection refused\n",
			want: "./bad/x.go:3: dial tcp 127.0.0.1:PORT: connect: connection refused\n",
		},
		{
			name: "a capitalised goroutine id becomes N",
			out:  "@GUARD@/bad/x.go:3: [Goroutine 22 in state select, 1 minutes]\n",
			want: "./bad/x.go:3: [Goroutine N in state select, 1 minutes]\n",
		},
		{
			name: "a lowercase goroutine id becomes N",
			out:  "@GUARD@/bad/x.go:3: goroutine 22 [running]:\n",
			want: "./bad/x.go:3: goroutine N [running]:\n",
		},
		{
			name: "a race report reads the same whichever side is the read",
			out: "WARNING: DATA RACE\n" +
				"Read at 0x00c000096168 by goroutine 10:\n" +
				"  example.com/x.F()\n" +
				"      @GUARD@/bad/x.go:5 +0x30\n" +
				"\n" +
				"Previous write at 0x00c000096168 by goroutine 9:\n" +
				"  example.com/x.G()\n" +
				"      @GUARD@/bad/x.go:9 +0x44\n" +
				"\n" +
				"Goroutine 10 (running) created at:\n" +
				"  example.com/x.H()\n" +
				"\n" +
				"Goroutine 9 (finished) created at:\n" +
				"  example.com/x.H()\n",
			want: "WARNING: DATA RACE\n" +
				"Access at 0xADDR by goroutine N:\n" +
				"  example.com/x.F()\n" +
				"      ./bad/x.go:5\n" +
				"\n" +
				"Previous access at 0xADDR by goroutine N:\n" +
				"  example.com/x.G()\n" +
				"      ./bad/x.go:9\n" +
				"\n" +
				"Goroutine N (STATE) created at:\n" +
				"  example.com/x.H()\n" +
				"\n" +
				"Goroutine N (STATE) created at:\n" +
				"  example.com/x.H()\n",
		},
		{
			name: "a race report with the write and the read swapped reads the same",
			out: "WARNING: DATA RACE\n" +
				"Write at 0x00c000096168 by goroutine 9:\n" +
				"  example.com/x.G()\n" +
				"      @GUARD@/bad/x.go:5 +0x30\n" +
				"\n" +
				"Previous read at 0x00c000096168 by goroutine 10:\n" +
				"  example.com/x.F()\n" +
				"      @GUARD@/bad/x.go:9 +0x44\n" +
				"\n" +
				"Goroutine 9 (finished) created at:\n" +
				"  example.com/x.H()\n" +
				"\n" +
				"Goroutine 10 (running) created at:\n" +
				"  example.com/x.H()\n",
			want: "WARNING: DATA RACE\n" +
				"Access at 0xADDR by goroutine N:\n" +
				"  example.com/x.G()\n" +
				"      ./bad/x.go:5\n" +
				"\n" +
				"Previous access at 0xADDR by goroutine N:\n" +
				"  example.com/x.F()\n" +
				"      ./bad/x.go:9\n" +
				"\n" +
				"Goroutine N (STATE) created at:\n" +
				"  example.com/x.H()\n" +
				"\n" +
				"Goroutine N (STATE) created at:\n" +
				"  example.com/x.H()\n",
		},
		{
			name: "read at not at the start of a line stays",
			out:  "@GUARD@/bad/x.go:3: could not Read at the offset\n",
			want: "./bad/x.go:3: could not Read at the offset\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			alpha := newGuard("alpha", func(g *guard) {
				g.checks = []check{{kind: "bad", cmd: "@LOGS@/bin/check @GUARD@/bad", out: tt.out, exit: 1}}
			})
			dir := newFixture(alpha).build(t)
			want := "<!-- generated:output-bad -->\n" +
				"## Output on bad/\n" +
				"\n" +
				"```\n" +
				"$ bin/check ./bad\n" +
				tt.want +
				"(exit status 1)\n" +
				"```\n" +
				"<!-- /generated:output-bad -->\n"

			r := generate(dir)

			equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
			equal(t, want, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected the run-to-run number normalised and the guard dir still rewritten to .")
		})
	}
}

func TestRun_NormalisesGuardsDirectoryAndSiblingGuardPaths(t *testing.T) {
	t.Parallel()
	alpha := newGuard("alpha", func(g *guard) {
		g.checks = []check{{
			kind: "bad",
			cmd:  "@LOGS@/bin/check @DIR@/beta/x.go @GUARD@/bad @DIR@",
			out: "@DIR@/beta/x.go:3: sibling\n" +
				"@GUARD@/bad/x.go:3: own\n" +
				"root @DIR@\n",
			exit: 1,
		}}
	})
	dir := newFixture(alpha).build(t)
	want := "<!-- generated:output-bad -->\n" +
		"## Output on bad/\n" +
		"\n" +
		"```\n" +
		"$ bin/check ../beta/x.go ./bad ..\n" +
		"../beta/x.go:3: sibling\n" +
		"./bad/x.go:3: own\n" +
		"root ..\n" +
		"(exit status 1)\n" +
		"```\n" +
		"<!-- /generated:output-bad -->\n"

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected a sibling guard's path relative to the guards directory, the guards directory itself .., and the guard's own directory still .")
}

func TestRun_NormalisesTheUsersHome(t *testing.T) {
	alpha := newGuard("alpha", func(g *guard) {
		g.checks = []check{{
			kind: "bad",
			cmd:  "@LOGS@/bin/check @GUARD@/bad /home/tester",
			out: "/home/tester/.cache/go-tmp/x\n" +
				"cache \"/home/tester\" gone\n" +
				"at /home/tester: no\n",
			exit: 1,
		}}
	})
	dir := newFixture(alpha).build(t)
	t.Setenv("HOME", "/home/tester")
	want := "<!-- generated:output-bad -->\n" +
		"## Output on bad/\n" +
		"\n" +
		"```\n" +
		"$ bin/check ./bad $HOME\n" +
		"$HOME/.cache/go-tmp/x\n" +
		"cache \"$HOME\" gone\n" +
		"at $HOME: no\n" +
		"(exit status 1)\n" +
		"```\n" +
		"<!-- /generated:output-bad -->\n"

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected the home directory written $HOME in command and output where it ends at a path boundary")
}

func TestRun_SpecificPathRulesWinOverTheHomeRule(t *testing.T) {
	alpha := newGuard("alpha", func(g *guard) {
		g.checks = []check{{
			kind: "bad",
			cmd:  "@LOGS@/bin/check @GUARD@/bad",
			out: "@GUARD@/bad/x.go:3: own\n" +
				"@DIR@/beta/x.go:3: sibling\n" +
				"@HOME@/other/x.go:3: elsewhere\n",
			exit: 1,
		}}
	})
	home := t.TempDir()
	dir := newFixture(alpha).buildIn(t, filepath.Join(home, "guards"))
	setHomeWithoutTelemetry(t, home)
	want := "<!-- generated:output-bad -->\n" +
		"## Output on bad/\n" +
		"\n" +
		"```\n" +
		"$ bin/check ./bad\n" +
		"./bad/x.go:3: own\n" +
		"../beta/x.go:3: sibling\n" +
		"$HOME/other/x.go:3: elsewhere\n" +
		"(exit status 1)\n" +
		"```\n" +
		"<!-- /generated:output-bad -->\n"

	r := generate(dir)

	equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
	equal(t, want, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected the guard dir and the guards dir rewritten before the home rule even when both lie under the home directory")
}

func TestRun_HomeThatSurvivesNormalisationFailsNamingGuardAndPrefix(t *testing.T) {
	tests := []struct {
		name string
		cmd  string
		out  string
	}{
		{name: "in the output at a longer name", cmd: "@LOGS@/bin/check @GUARD@/bad", out: "/home/testerx/y\n"},
		{name: "in the command at a longer name", cmd: "@LOGS@/bin/check /home/testerx/y", out: "found it\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alpha := newGuard("alpha", func(g *guard) {
				g.checks = []check{{kind: "bad", cmd: tt.cmd, out: tt.out, exit: 1}}
			})
			dir := newFixture(alpha).build(t)
			t.Setenv("HOME", "/home/tester")
			before := snapshot(t, dir)

			r := generate(dir)

			equal(t, 2, r.code, "expected exit 2 for text that still holds the home directory; it printed: "+r.output())
			contains(t, r.output(), "alpha", "expected the error to name the guard")
			contains(t, r.output(), "/home/tester", "expected the error to name the leaked prefix")
			equal(t, before, snapshot(t, dir), "expected nothing written")
		})
	}
}

func TestRun_NoHomeRuleWhenHomeIsUnsetEmptyOrRoot(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T)
	}{
		{name: "unset", setup: func(t *testing.T) {
			t.Setenv("HOME", "x")
			os.Unsetenv("HOME")
		}},
		{name: "empty", setup: func(t *testing.T) { t.Setenv("HOME", "") }},
		{name: "root", setup: func(t *testing.T) { t.Setenv("HOME", "/") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			alpha := newGuard("alpha", func(g *guard) {
				g.checks = []check{{kind: "bad", cmd: "@LOGS@/bin/check @GUARD@/bad", out: "/home/tester/.cache/x\n/usr/lib/x\n", exit: 1}}
			})
			dir := newFixture(alpha).build(t)
			tt.setup(t)
			t.Setenv("GOPATH", t.TempDir())
			want := "<!-- generated:output-bad -->\n" +
				"## Output on bad/\n" +
				"\n" +
				"```\n" +
				"$ bin/check ./bad\n" +
				"/home/tester/.cache/x\n" +
				"/usr/lib/x\n" +
				"(exit status 1)\n" +
				"```\n" +
				"<!-- /generated:output-bad -->\n"

			r := generate(dir)

			equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
			equal(t, want, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected no home rewrite and no backstop")
		})
	}
}

func TestRun_ElidesTheSpewBlockWhoseOrderVaries(t *testing.T) {
	t.Parallel()
	const p = "        \t            \t+"
	seconds := p + "     (*impl.fieldInfo)({\n" +
		p + "      fieldDesc: (*filedesc.Field)({\n" +
		p + "       FullName: (protoreflect.FullName) (len=33) \"google.protobuf.Timestamp.seconds\",\n" +
		p + "       Index: (int) 0,\n" +
		p + "       Number: (protoreflect.FieldNumber) 1,\n" +
		p + "       Kind: (protoreflect.Kind) 3,\n" +
		p + "       nameJSON: (string) (len=7) \"seconds\"\n" +
		p + "      })\n" +
		p + "     })"
	nanos := p + "     (*impl.fieldInfo)({\n" +
		p + "      fieldDesc: (*filedesc.Field)({\n" +
		p + "       FullName: (protoreflect.FullName) (len=31) \"google.protobuf.Timestamp.nanos\",\n" +
		p + "       Index: (int) 1,\n" +
		p + "       Number: (protoreflect.FieldNumber) 2,\n" +
		p + "       Kind: (protoreflect.Kind) 5,\n" +
		p + "       nameJSON: (string) (len=5) \"nanos\"\n" +
		p + "      })\n" +
		p + "     })"
	before := p + "    fieldsByNumber: (map[int]int) (len=2) {\n" +
		p + "     1: (int) 0,\n" +
		p + "     2: (int) 1\n" +
		p + "    },\n"
	header := p + "    rangeInfos: ([]interface {}) (len=2) {\n"
	closing := p + "    },\n"
	after := p + "    oneofs: (map[string]int) <nil>\n" +
		"see rangeInfos in the dump above\n" +
		"rangeInfos: 5,\n"
	want := before +
		p + "    rangeInfos: <elided: order varies>\n" +
		after
	tests := []struct {
		name string
		out  string
	}{
		{name: "seconds first", out: before + header + seconds + ",\n" + nanos + "\n" + closing + after},
		{name: "nanos first", out: before + header + nanos + ",\n" + seconds + "\n" + closing + after},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			alpha := newGuard("alpha", func(g *guard) {
				g.checks = []check{{kind: "bad", cmd: "@LOGS@/bin/check @GUARD@/bad", out: tt.out, exit: 1}}
			})
			dir := newFixture(alpha).build(t)
			wantBlock := "<!-- generated:output-bad -->\n" +
				"## Output on bad/\n" +
				"\n" +
				"```\n" +
				"$ bin/check ./bad\n" +
				want +
				"(exit status 1)\n" +
				"```\n" +
				"<!-- /generated:output-bad -->\n"

			r := generate(dir)

			equal(t, 0, r.code, "expected generate to exit 0; it printed: "+r.output())
			equal(t, wantBlock, block(t, read(t, dir, "alpha/README.md"), "output-bad"), "expected the rangeInfos block elided to one line whichever entry comes first, the lines around it and other mentions of rangeInfos unchanged")
		})
	}
}
