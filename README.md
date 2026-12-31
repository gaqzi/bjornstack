# bjornstack

My attempt at trusting the code AI agents produce.

bjornstack is engineering judgment as code. It decomposes the standards you'd
normally keep in your head into four layers, tenets (WHY), strategies
(HOW), protocols (WHAT), and guards (CHECK), so both humans and AI agents
can follow them as protocols. The goal isn't removing human review, it's shrinking the effort of review
by making the output more cohesive and constrained from the start.

Think engineering manifesto with teeth.

I haven't solved trustworthy code. This is the experiment. The idea is that if
I make my standards explicit and enforceable enough, agents produce code that's
closer to what I'd write myself, and the review becomes "does this look right?"
instead of "what did it do and why?"

This is how *I* build software. You'll probably disagree with some of it.
That's the point, fork it, replace my opinions with yours, and you've got
your own stack. Mine is shortened to `bs` for a reason.

## Why this exists

AI agents write most of my code now. And I'm still reviewing the code because
I don't trust it, and [constraints are the path to trust][vc], so I create them to give
agents fewer options and therefore higher likelihood of doing what I want. Without explicit standards, I get
code that works but I *maybe* trust, and code I don't fully trust is code
I have to re-read, re-verify, and eventually rewrite.

[vc]: https://bjorn.now/crumb/2026-02-26-how-steve-yegge-gets-quality-when-vibing/

bjornstack makes my standards explicit, layered, and enforceable:

- **Tenets** — WHY: what matters and why
- **Strategies** — HOW: abstract, language-agnostic techniques
- **Protocols** — WHAT: short, concrete steps for one agent role, in one
  language or in any ([protocols/FORMAT.md](protocols/FORMAT.md))
- **Guards** — CHECK: mechanical enforcement, no judgment required

The difference from a typical engineering standards doc is the focus on
mechanical enforcement. An agent will follow the same steps time after time. A human won't.

The upfront work of writing tenets, strategies, and protocols exists so
you don't have to re-derive the reasoning every time. When a decision needs
revisiting, you trace back to the rationale and evaluate from first
principles, not from memory, nor from "we've always done it this way." As a
colleague liked to say, "the job is to optimize for 'thanks, past self.'"

## What this is for

The tenets here all come from trying to achieve these outcomes:

- **Deliver stable software, faster** — the right constraints and automation
  help avoid mistakes, and having them in place lets you adapt when
  circumstances change instead of being locked into long development cycles.

- **Limit the impact of incidents** — when something goes wrong (and it will),
  the blast radius is small, the signals are there, and the rollback is cheap.
  The litmus test: can an operator at 3am bring the system back to healthy
  without remembering edge cases or reading source code? If the system is
  clear enough to operate under pressure — names mean what they say, signals
  show what's broken, recovery doesn't require heroics — then the design is
  doing its job. Tenets like
  [No Shared Fate](tenets/no-shared-fate.md),
  [Don't Fly Blind](tenets/dont-fly-blind.md), and
  [Many More Much Smaller Steps](tenets/many-more-much-smaller-steps.md)
  work together to make incidents survivable rather than catastrophic.

## The four layers

### Tenets — WHY

High-level constraints that encode *why* something matters. Language-agnostic.

Each tenet has a name, a one-sentence constraint, Good and Bad cases,
violation examples, and a why. The name gives agents (and humans) a
shorthand. The constraint comes first; the Good and Bad cases illustrate it,
and the violations mark where it stops, so you can spot what *wrong* looks
like.

See [tenets/FORMAT.md](tenets/FORMAT.md) for the full format spec.

### Strategies — HOW

The abstract, language-agnostic technique that makes a tenet actionable.
Strategies describe a technique step-by-step in an idealized setting, without
language-specific constraints. Most tenets get one.

**Strategies are primarily an authoring tool.** They are consumed when
generating protocols and are available as reference material
when a generated protocol needs disambiguation. Their purpose is to express
abstractly *what the technique is* before getting pulled into the specifics of
a target language or stack. This matters for growth — when you add a second or
third language, the strategy ensures consistency across all protocols derived
from it.

See [strategies/FORMAT.md](strategies/FORMAT.md) for the full format spec.

### Protocols — WHAT

Short lists of concrete steps for one agent role, such as the builder:
`go-red` for tests in Go. Instead of one document per strategy per language, each protocol
holds only the steps its role takes, grouped by the situation they
apply to, and each step cites the one rule it applies.

Protocols are compiled from the layers above plus language configuration.
When inputs change (a strategy is refined, a tenet is added), protocols
are recompiled. This keeps the intellectual work in the input layers where
it belongs and avoids a combinatorial maintenance burden across languages.

See [protocols/FORMAT.md](protocols/FORMAT.md) for the format and
[docs/WORKFLOW.md](docs/WORKFLOW.md) for the full protocol architecture.

### Guards — CHECK

Mechanical checks that block violations before they land. If there's no wiggle
room, it's a guard, implemented as linter rules, CI checks, or other automated
gatekeepers. Guards don't advise, they reject. The `// nolint` escape hatch
exists but should be exceedingly rare.

If you've read Building Evolutionary Architectures, these are
[fitness functions](https://www.thoughtworks.com/insights/books/building-evolutionaryarchitectures-second-edition),
automated integrity checks that protect specific properties of the codebase.
Linter rules are one implementation. The layer could grow to include other
automated checks over time.

## How things move between layers

Tenets are discovered first. When a tenet needs an abstract technique
to be actionable, it becomes a strategy. When a role needs concrete steps,
strategies are composed into protocols. When a protocol step can be checked
with zero human judgment, it becomes a guard.

```
Tenet        → WHY     "Tests must not contain conditional logic"        ← loaded into project
Strategy     → HOW     Data-Driven Test Cases (the abstract technique)   ← input to protocol generation
Protocol     → WHAT    Go: table-driven tests with t.Run subtests        ← generated, loaded into project
Guard        → CHECK   testnoifs linter: rejects if/switch in tests      ← loaded into project, runs automatically
```

Tenets flow through strategies to protocols, each for one language or for
any. Protocols are generated from the layers above — they compose multiple
strategies into stage-based workflows (design, implementation, review).
Not everything reaches the guard layer — some protocol steps require
judgment and can't be mechanized. And some tenets are pure judgment calls
that stay tenets without strategies or protocols.

## Language support

| Language   | Status      |
|------------|-------------|
| Go         | In progress |

Tenets and strategies are shared across all languages. A protocol is for
one language, or for any. Guards are language-specific.

## Installation

The plugin's scripts need GNU coreutils, bash, git, python3 and jq on
`PATH`. Install the Claude Code plugin from this repo:

```bash
claude plugin marketplace add gaqzi/bjornstack
claude plugin install bjornstack@bjornstack
```

workflow is installed beside bjornstack, from the skills--private
marketplace, with two more commands:

```bash
claude plugin marketplace add github:gaqzi/skills--private
claude plugin install workflow@gaqzi--private
```

The plugin carries `tenets/`, `strategies/`, `languages/` (Go, plus
the Node and Python conventions, marked unreviewed), `agents/` and its
skills. `/bjornstack:feature-design` settles a feature with its owner,
and `/bjornstack:story-definition` turns a settled phase of it into
stories. `/bjornstack:triage` sorts the bugs and small changes that wait
into phases and single stories. workflow no longer ships a story-definition, so with both
plugins installed there is one, bjornstack's.

`/bjornstack:dispatch` runs one phase from written to landed: one
`builder` builds its stories in order, and the whole is reviewed once by
`reviewer-spec`, `reviewer-quality` and, when the change calls for it,
`reviewer-security`. The agents are in `plugin/agents/`.

`/bjornstack:project-setup install` gives a repo the convention for
tracking its work and decisions, and `/bjornstack:project-setup update`
brings a set-up repo to the current one. Only you can start it. It keeps
two of the [project records](docs/WORKFLOW.md#project-records) in the
repo: `.bjornstack/project-areas.json`, the areas the work is about, and
`.bjornstack/project-setup.json`, the release the repo is on.

bjornstack reaches a project through three channels: the plugin, the
Go module and the flake; see [bs-lblc](docs/decisions.md) for the
decision.

The agent-facing rules (skills, agents, tenets, strategies,
languages) come through this plugin.

The Go guards come as one Go module,
`github.com/gaqzi/bjornstack/guards/go`. Pin it in a project, and
update it later with `@latest`:

```bash
go get -tool github.com/gaqzi/bjornstack/guards/go/cmd/bs-guards-go@<version>
go get -tool github.com/gaqzi/bjornstack/guards/go/cmd/bs-guards-go@latest
```

Run `go tool bs-guards-go check` beside `go test`: it runs every guard
that does not run the tests again. Run `go tool bs-guards-go ci` in CI:
it runs what `check` runs, then the tests in several time zones and
shuffled under `-race`, which are apart because they cannot use go's test
cache. The project provides golangci-lint v2 on PATH, and keeps only its
go.mod and go.sum lines and its own `.bjornstack/` records.

The guards have their own semver version, from 0.1.0, which
`bs-guards-go -version` prints.

The shared checks, which any project can use whatever its languages,
come as a package in this repo's Nix flake, holding the commands
`bs-fmt`, `bs-test` and `bs-mutate`. Add bjornstack as an input in the
project's `flake.nix`:

```nix
inputs.bjornstack.url = "github:gaqzi/bjornstack";
```

and put the package in its dev shell:

```nix
packages = [ bjornstack.packages.${system}.default ];
```

Do not override bjornstack's nixpkgs (no
`inputs.bjornstack.inputs.nixpkgs.follows`): the package carries the
tools its checks run at the versions bjornstack tested. The project's
flake.lock pins a commit, `bs-fmt --version` prints it, and this moves
it to the newest commit on main:

```bash
nix flake update bjornstack
```

The package also holds `bs-mutate`, which lists the changed lines of Go
where no test would notice a fault, and `gomagi`, which it runs. Run it
inside a Go module, with `go` on PATH, over the whole module or over
packages, as patterns that `go test` takes, read from the current
folder:

```sh
bs-mutate
bs-mutate ./internal/notification
bs-mutate --since main
```

With `--since <ref>` the lines are those that differ from `<ref>`,
anything git reads as a commit, committed or not, new untracked files
included; without it `<ref>` is HEAD. It goes with packages too.

With packages, only their changed lines are mutated and only their tests
are run. That is quicker, and may list lines that tests of other packages
would catch: the run with no package is the one that counts. Paths are
listed from the module's root either way.

It makes mutants of the lines that differ from HEAD, new files included,
and lists each line with a mutant that no test caught, with the mutants
under it. A mutant is one small change to a line of code, made to see
whether a test notices; it is caught when a test fails because of it or
the tests do not end in time. No line is mutated in a file the build
leaves out (build tags), in a generated or a cgo file, in a file with
`//line` directives, or in code marked `//gomagi:ignore`, so "No changed
line of Go to mutate." says nothing about those.

The tests of mutated code run closed off in bubblewrap: with no network
and none of the machine's processes or environment, and what they write
in the repository is thrown away. Sockets under `/run` are not there; a
socket in a folder the tests can read, such as one on PATH, can still be
connected to. It needs Linux; on a Mac `bs-mutate` refuses to run.

The project's `script/fmt`, executable, is this text and nothing more:

```sh
#!/usr/bin/env -S nix develop --no-warn-dirty -c sh
cd "$(dirname "$0")/.." && exec bs-fmt "$@"
```

It rewrites the markdown that changed since the branch left main,
wrapped at 72 columns, and leaves managed blocks
(`<!-- owner:name -->` to `<!-- /owner:name -->`) as they are. `--all`
takes every tracked file. With `CI` set nothing is written, and each
tracked file that is not formatted fails the run.

After all formatters it fails each file that is over 2,000 lines and has
more lines than where the branch left main. It counts the files changed
since then, committed or not, and the new files git does not ignore, with
and without `--all` and `CI`; binary files, files that say they are
generated and known lock files are left out
([which those are](docs/WORKFLOW.md#project-records)). With nothing to
compare with, such as in a shallow clone, every other file over 2,000
lines fails.

A project can list files that the markdown check, the size check or both
leave alone, each with a reason, in
[`.bjornstack/checks.toml`](docs/WORKFLOW.md#project-records). The
project's own formatters still get them.

Formatters only that project needs go in `script/fmt.d/`, at the
repository's root. Each executable file there is one formatter; other
files are skipped, and `markdown` and `size` are refused as names,
because the shared checks have them. They run in name order, after the
markdown formatter, with the repository's root as working directory and
the `PATH` and `PYTHONPATH` of the project's dev shell. A formatter is
called twice:

- `<formatter> file-types` prints the file types it formats, without the
  dot and with spaces between them, such as `go` or `ts tsx`, or `*`
  alone.
- `<formatter> fmt <file>...` formats the files. With `CI` set the call
  is `<formatter> fmt --check <file>...`, which reports and writes
  nothing.

The files are those of the run whose names end in one of the types, all
in one call, as paths from the repository's root; with none, `fmt` is
not called. A path that starts with `-` is given with `./` in front, so
that it is not read as an option. A formatter that prints `*` takes no
files and runs in every run. One that exits with anything but 0, from
either call, or cannot be started fails the run, and the others still
run.

The project's `script/test`, executable, is this text and nothing more,
unless it has to install something before `script/fmt` can run:

```sh
#!/usr/bin/env -S nix develop --no-warn-dirty -c sh
cd "$(dirname "$0")/.." && exec bs-test "$@"
```

Run it with no names for every suite, or name the ones to run:

```sh
script/test
script/test go node
```

It runs `script/fmt`, with suite names or without, then the suites one
after the other in name order, and prints whether each passed, how long
it took and which tests failed. All they print goes to a log in
`tmp/test/`. For a failure that no failed test explains, the last lines of
the output are shown. Each file directly in `script/test.d/` is a suite, a
script that must be executable; subfolders and names that start with a dot
are not suites. A suite is given these flags:

| flag              | given          | what the suite does with it                                                                                        |
| ----------------- | -------------- | ------------------------------------------------------------------------------------------------------------------ |
| `--reports=<dir>` | always         | writes its JUnit XML files there, any number, named `*.xml`; the path is absolute and the folder is new and empty  |
| `--keep-going`    | when CI is set | runs every step even after one failed, then fails if any did                                                       |

A suite skips a flag it does not know. Its steps run in the order the
script has them, the slowest last, and without `--keep-going` it stops
after the first step that fails.

- A Go suite needs `gotestsum` in the project's dev shell, to write its
  report, and runs `go vet` before it.
- A Playwright suite sets `PLAYWRIGHT_JUNIT_INCLUDE_RETRIES`, so that
  its report names the flaky tests.

A project limits how long each suite takes, in seconds, in
[`.bjornstack/test-limits.toml`](docs/WORKFLOW.md#project-records):

```toml
[go]
warn = 20
fail = 35
```

A suite without both limits gets the defaults, a `warn` of 30 and a
`fail` of 45, and an `Error:` line on every run, also when the run does
not name it, until both are set. An entry that names no suite gets an
`Error:` line too. Neither fails the run.

A suite that takes longer than `warn` gets an over-budget line under its
own, with its slowest tests, the machine's 1-minute load as the suite
started and its core count. One that takes longer than `fail` is also
FAILED, unless every test passed and the machine was busy, with a load of
at least its core count: a busy machine only warns. A slow suite always
runs to its end. An over-budget line is a reason for the agent that sees
it to file follow-up work on the suite's speed in the project's tracker.

A project that uses the method keeps its records about the project in
a `.bjornstack/` directory; see
[Project records](docs/WORKFLOW.md#project-records).

## Development setup

Install [Nix](https://nixos.org/download) with flakes enabled, enable
[direnv](https://direnv.net) so the flake's shell loads when you enter
the repo, then run `script/bootstrap`. The flake pins Python, Go, uv and
jq, and provides `bd` for a machine that has none; bootstrap installs the
Python dev dependencies and sets up the eval folder and its Claude login.

Run `script/test` for every suite, or name one, as in `script/test go`.
File a bead for a suite that is over budget.

<!--
## Planned guards (Go)

- **testnoifs**, no `if` statements in test bodies
- **testifyonlyrequire**, use `require` over `assert` (fail fast, don't
  accumulate errors)
- **remembrall**, dynamic nudges for things that must change together
- **typedecl**, keep type invariants true through changes
-->

## License

This work is licensed under [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).
