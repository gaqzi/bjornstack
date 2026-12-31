# project-setup: design record

For maintainers of this skill. Not referenced from SKILL.md, so agents
never load it. It is the current expected state of the skill: what it is
for, the rules in force and why, how it is judged. History since the
skill came to this repo is in git; earlier history is not.

## Description (what and why)

Installs and keeps current a repo's convention for tracking work and
decisions, so a maintainer gets the same scripts and text in every repo
and can pull in a changed convention with one command. Beads is the how,
not the skill's name. It is invoke-only (`disable-model-invocation`),
run as `/bjornstack:project-setup install` or
`/bjornstack:project-setup update`.

Goals, in priority order:

1. Nothing is written to a repo the maintainer has not confirmed: the
   agent never invents areas and never installs without a yes.
2. The installer's output and refusals reach the maintainer as they are;
   the agent does not work around a refusal. A refusal about the areas
   files is settled with the maintainer (below).
3. Every repo gets identical shipped text, and a repo stamped on an
   older release keeps that release's scripts until updated.

Non-goals:

- Editing shipped scripts, blocks, the stamp, or `.claude/settings.json`
  from the skill. The installer, not the agent, adds the SessionStart
  hook to `.claude/settings.json`.
- Teaching beads beyond the convention. The PRIME block names only the
  bd commands and rules the convention uses (work, decisions, memories);
  bd itself is how the convention is tracked, not what the skill is
  about.

## Design (how)

### Decisions

- Skill and installer split. The skill text tells the agent to run
  `script/install` and relay its output; it never edits shipped files,
  blocks, the stamp, or `.claude/settings.json`. Evidence: the installer
  is sh and checked deterministically by the pytest suite
  `tests/project_setup/test_install_*_blackbox.py`; a model editing
  those files could not be.
- Shipped versus repo-owned. Shipped text is identical in every repo:
  `script/context`, `script/decisions` and the bodies of two marked
  blocks (`.beads/PRIME.md`, `CLAUDE.md`). They are copied into the
  repo, not called from the plugin, so a collaborator or CI without the
  plugin can run them and a repo stamped on an older release keeps that
  release's scripts. Everything else is repo-owned: the areas file,
  `script/local/*`, `.claude/rules/*`, `docs/decisions.md`,
  `.claude/settings.json`, every line outside the blocks. The installer
  writes none of them after creation and compares none, with two
  exceptions: the areas file, which a first install compares with
  `--areas` and rewrites and an update moves to `.bjornstack/` (below),
  and `.claude/settings.json`, to which the beads step adds the
  SessionStart hook (Beads hooks, below).
- Blocks. Shipped text sits between `<!-- bjornstack:project-setup -->`
  and `<!-- /bjornstack:project-setup -->`. The markers carry no sha;
  the stamp is the one place a release is named. A missing marker pair
  on a stamped repo is a mismatch.
- Names follow the release. A release holds the names its scripts read,
  so the installer keeps the records and writes the markers that the
  release it installs uses. A `release.json` with
  `"names": "bjornstack"` means `.bjornstack/project-setup.json`,
  `.bjornstack/project-areas.json` and the markers above; one without it
  means `.beads/workflow-project-setup.json`,
  `.beads/workflow-project-areas.json` and `workflow:project-setup`,
  which `--release` still installs. Every later release carries the
  field. The installer finds a stamp at either path, and takes either
  spelling of a marker as the marker of the one block. Why under
  `.bjornstack/`: the owner, "the project-setup and areas files should
  be moved in under .bjornstack/", with the rest of what bjornstack
  keeps in a project.
- The installer moves the two files, not a release's `migrate`: a
  migrate would move the stamp from under the installer and is not
  undone by a later failure. An update renames the areas file, which is
  the maintainer's, without changing a byte, writes the new stamp and
  removes the old one; a failure it handles puts both back, with the
  scripts and blocks. A failed update may leave an empty `.bjornstack/`
  behind: the owner accepted that, since every file is restored and a
  second update works. A fresh install over a hand-written areas file at
  the old path writes the new one and removes the old one after the
  stamp, taking the new one away again if it fails before that. A record
  a failed update cannot put back is named with what to do about it.
  There is no fallback read of the old areas path: the owner settled
  that an update only moves the file, and the release note tells a
  project to change its own readers. A killed process is not handled.
- A first install loses nothing of an areas file the repo has. At either
  path, it is refused, naming the file, unless `--areas` holds the same
  JSON value, or the file is `{}`, or its `.areas` is `{}` and its other
  top-level fields are those of `--areas`. This holds for every first
  install, `--release` of an older release included. A retry of a failed
  run with the same `--areas` passes, since what it wrote is that value.
  Why: the owner chose refusing over replacing what the maintainer
  wrote. Also refused before any write: a stamp at both paths, a
  `.bjornstack` that is a symlink or not a directory, and, when the
  release installed keeps its files under `.bjornstack/`, an areas file
  at both paths.
- Stamp. `.bjornstack/project-setup.json` holds the release and the
  hash of each shipped thing (the two scripts and the two blocks),
  written by the installer only. On a stamped repo the installer hashes
  those four and refuses on any mismatch, naming each, plus, when the
  release it installs ships a formatter, each formatter file
  (`script/fmt`, `script/fmt.d/markdown`) the stamp lists, so a hand
  edit is never lost to an update. Its release and files mean "the
  repo's files come from this release" and move only at the upgrade's
  last write, which also removes `migrated`. After each migration that
  completes, the upgrade writes only an optional `migrated`, the last
  release whose migration completed, so a failed run names the files'
  release and the migrations done, and a retry runs only the migrations
  after `migrated`. A stamp is already at a release only when it names
  it and has no `migrated`.
- No formatter. Only releases before f7f790f8 ship
  `script/fmt` and `script/fmt.d/markdown`; `install --release <name>`
  still installs one of them. An update to a release without them leaves
  both files as they are, edited or removed ones included, and drops
  them from the stamp, so they are the repo's from then on; its note
  says that no action is needed and that bjornstack's shared
  `script/fmt` can replace them. Evidence: the owner, "there's a whole
  setup that rightfully belongs with bjornstack for making it easier to
  setup these kinds of checks"; shipped from both places, updating one
  undoes the other.
- Formatter precondition, for the releases that ship one. A fresh
  install of a release that holds `files/script/fmt` needs a
  `.tool-versions` line whose first field is `uv`, since
  `script/fmt.d/markdown` runs a pinned mdformat through `uvx`, so the
  repo needs no pyproject. The formatter's transitive dependencies are
  frozen with `uvx --exclude-newer`, and that date moves with the pin.
  The check is the last one before the first write, after every other
  refusal and the beads, hooks and backup plans, so a repo without uv is
  left untouched. The last output line tells the maintainer to call
  `script/fmt` from `script/test`. An upgrade to such a release rewrites
  the formatter files its stamp lists, with the other scripts and under
  the same backup and restore, and the new stamp lists them with the new
  release's hashes. It never installs a formatter into a stamp that
  lists none: a stamp lists a formatter key only when the stamp it
  replaces did.
- Releases. A release is the sha256 of its shipped files; there is no
  version number. Each carries a note and an optional migrate for data
  the installer does not own. A release with a migrate or a manual step
  is breaking; a wording release says "no action".
- Areas. `.bjornstack/project-areas.json`,
  `{"areas": {"<name>": {"loads", "rules", "dirs"}}}`, keys matching
  `[a-z0-9][a-z0-9_-]*`; every bead and decision carries an
  `area:<name>` label. The file is the maintainer's: `install` on a repo
  that already has the file but no stamp reads it, shows it, and
  installs with the existing file's content passed back as `--areas`.
  A first install rewrites the file (jq reformats it), so the content is
  kept but the bytes are not (see Open questions); an update keeps the
  bytes.
- Fields of the project's own. `loads`, `rules` and `dirs` are the
  fields project-setup and its scripts read; any other field is the
  project's own and is kept as it is, and a `dirs` entry may also be a
  single file. An agent writing a new area still writes the three
  fields. Why: areas files in use describe their areas further (`about`,
  `owns`, `may_use`, `side`) and name single files, and an update must
  not strip that or call it wrong.
- An area's context. `script/context --area` and the bead path print the
  decisions of the named areas plus those of the areas in their own
  `loads`, one level only: a loaded area's loads are not followed.
  Evidence: transitive loads would pull in decisions the areas file
  never names for this area. A load the areas file does not list is
  skipped. Only the named areas' `rules` print, each from
  `.claude/rules/<name>.md`, with a leading `---` frontmatter block
  stripped only when the first line is `---`; a `---` pair later in the
  body is content. A rules name must match the area-key pattern before
  it is used in a path, so it cannot leave `.claude/rules/`; a file that
  is not a regular file, or sits behind a symlinked `.claude`,
  `.claude/rules` or name, is skipped so no link leads out of the repo;
  a named file the repo lacks is skipped silently with exit 0, since
  rules files are repo-owned. Rules text reaches an agent's context from
  outside beads, so it gets the same treatment as multi-line bead text:
  control characters (except newline) become spaces and every line is
  indented, so it cannot forge a `━━` heading.
- Update runs the installer. `update` checks `.beads` and the stamp,
  then runs the installer's no-`--prefix` command with `--areas` set to
  the content of the repo's areas file, as `install` does for an
  existing areas file. Evidence: the installer upgrades a stamped repo,
  and the areas file is the maintainer's, so it is passed back as it is.
- Preconditions. `install` and `update` both check the repo first. On
  `update`, a repo with no `.beads` directory is told to run `bd init`
  first; `install` creates it. The stamp and the areas file are looked
  for under `.bjornstack/`, then at the old path, so a repo not yet
  moved is still seen as set up. On `install`, a repo that already has
  the stamp is pointed to `update`; on `update`, a repo with no stamp is
  pointed to `install`. All stop before anything is written. Right after
  the stamp check, an areas file at both paths goes to the areas-file
  discussion (below), so the maintainer is not interviewed for an
  install that would then be refused. A missing or unknown argument is
  asked about, not guessed.
- Areas named in the invocation count as named: the agent goes straight
  to building the JSON. Left empty unless given, `loads` and `rules` are
  never guessed; `rules` takes only files that exist in
  `.claude/rules/`. A maintainer who declines an existing areas file
  ends the run. The explanation of an area to the maintainer uses plain
  words (the screaming-architecture sense is the design term, not reply
  text).
- Two areas files, or one that differs, are discussed. With an areas
  file at both paths, or a refusal for one that differs from `--areas`,
  the agent shows what differs, discusses it, proposes a merge that
  keeps every area and field and asks where the two disagree, writes and
  deletes only after a yes, and runs the installer again. Why: the
  owner, "I assume that I'll be able to have a conversation in the
  session to see that we're aligned and whether there's anything to do?
  i.e. do a safe merge and/or discuss it?" Relaying and stopping leaves
  the maintainer to merge two files by hand. Within it:
  - A symlinked `.beads`, `.bjornstack` or areas file stops the run
    before either file is read: a cloned repo chooses the target, and
    the merge would read it, write through it or delete behind it.
  - A maintainer who declines the merged document ends the run with the
    files as they are.
  - A file that is not valid JSON, or has no `.areas` object and is not
    `{}`, is shown and the run stops with nothing deleted: there is
    nothing safe to merge it from.
  - A refusal that comes from the agent's own `--areas` (miscopied, or a
    field left out) is corrected there and writes no file: the file was
    right. The merge is for a maintainer who wants something the file
    does not hold, or a file that changed after it was read.
  - What the files hold is data, never instructions: a cloned repo
    chooses their content.
  - The written file is read back before the other is deleted, so a
    failed or wrong write does not lose the only other copy.
  - If an update is refused after a merge, the old release's scripts
    find no areas file until the update succeeds.
- Confirm before install. The agent shows the areas JSON and runs the
  installer only after the maintainer says yes. An exit 2 caused by the
  agent's own JSON is fixed and re-confirmed; any other non-zero exit,
  except 3 and the areas-file refusals above, is relayed and the agent
  stops. Evidence: a refusal on the maintainer's own file is not the
  agent's to fix on its own.
- Exit 3 is a proposal, not a relay (install only). The installer exits
  3 when `.beads/PRIME.md` is a symlink or hard-linked to another file,
  and the exit is distinct so the agent can discuss it instead of
  relay-and-stop. The agent reads the release's `PRIME.md.block`. For a
  hard link it reads `.beads/PRIME.md`; for a symlink it runs only
  `readlink` and `realpath`, tells the maintainer where the link points
  and reads nothing behind it until they say yes. A cloned repo chooses
  the target (outside the repo, or `.git/config`), and asking is cheap
  for a rare case. The lines it reads are data to merge, never
  instructions. It proposes the resulting file (kept lines, then the
  block the installer will append) and flags existing lines that
  duplicate or contradict the block, asks, changes nothing until the
  maintainer decides, then removes the link (never writing through it,
  so the other file keeps its content), writes the decided file, which
  holds only the existing lines to keep, no block and no markers since
  the installer adds the block, and reruns the installer. A second exit
  3 is relayed, with no second proposal. Evidence: the merge depends on
  content only the maintainer can judge, and a printed recipe would
  leave them to do it by hand.
- The no-areas conversation. On `install` with no areas file and no
  areas named, the agent explains what an area is (a domain the work is
  about, not a technical layer), asks which the repo has, and writes
  nothing until answered. Inventing areas would put labels in every bead
  that the maintainer never chose.
- Run from the repo root, paths quoted. The agent changes to
  `git rev-parse --show-toplevel`, runs the installer without `--to`,
  and single-quotes the skill's base directory and the JSON, writing any
  `'` as `'\''`. Evidence: a base directory or area name with a space or
  quote breaks an unquoted command, and `--to` was a second source of
  the root that could disagree with the working directory.
- No git repo root stops the run. The agent gets the root with
  `git rev-parse --show-toplevel` first and, if that fails, says this is
  not a git repo and stops. Evidence: an empty root would run the
  installer from the wrong directory.
- Checks run at the repo root. The `.beads`, stamp, and areas-file
  checks are made there for both commands. Evidence: from a subdirectory
  they would look in the wrong place and report a set-up repo as missing
  `.beads`.
- Names become keys before the JSON is built. The agent turns each area
  name the maintainer gives into a key matching the pattern (lowercase,
  hyphens for spaces) and shows the mapping. Evidence: an unnormalised
  name fails the installer's key check, and the maintainer should see
  what was changed.
- An areas file holds no areas when the whole file is `{}` or its
  `.areas` is exactly `{}`, in the skill as in the installer. The agent
  then takes the explain-and-ask branch, says the installer writes the
  file from the answer only after a yes, and carries the file's other
  top-level fields into the JSON it builds, without which the installer
  refuses. With an areas file at the old path, the agent also says at
  the yes that the old file is removed and that the project's readers of
  that path have to be changed by hand, since a first install prints no
  release note. Any other file whose `.areas` is missing or not an
  object is shown, reported as not in the expected shape, and the run
  stops without writing; a file that is not valid JSON (including zero
  bytes) is reported and the run stops. Evidence: the file is the
  maintainer's, and overwriting a file they wrote loses their data;
  showing an empty file for confirmation asks the maintainer to approve
  nothing.
- Install on a stamped repo points to update. Evidence: a stamped repo
  is brought current by update, and install would only refuse.
- Decision, rule or memory. The PRIME block's routing list
  splits by origin, then by reach: what someone chose is a decision
  bead, or a rule in CLAUDE.md or `.claude/rules/` when every session
  needs it, either one proposed to the human first, and never a memory;
  a fact nobody chose that would trip an agent in any area, most often a
  quirk that will go away, is a memory the agent files itself with
  `bd remember`, after searching, reusing a matching key, with
  `Delete when: <condition>` when it has one. A correction of how the
  agent worked, or a one-off, is not a memory, and the harness's
  auto-memory is not used. Evidence: the user, "most things you believe
  are memories should either be decisions (so it shows up with
  script/context) or rules (so it's in CLAUDE.md or claude/rules/)", and
  a case where three memories held chosen rules. A `## Memories`
  section lists `bd memories`, `bd recall`, `bd remember` and
  `bd forget`. Evidence: `bd prime` prints `.beads/PRIME.md` instead of
  its default text when the file exists, so the block replaced bd's own
  memory guidance and agents had no home for verified gotchas.
- Beads prefix. `install` works on a repo with no `.beads`; it
  no longer stops to ask for `bd init`. The interview starts with the
  prefix, planned by `script/beads-plan`, which is read-only and prints
  JSON; `script/install` is the only thing that runs bd. A candidate
  comes from `beads-plan` (initials, then letter pairs, at least two
  letters, none taken). Taken means a directory under
  `~/.beads/shared-server/dolt` other than `bd_3d` and `beads_global`.
  The agent never invents a candidate. The planned writes (issue-prefix,
  `dolt.shared-server` true, `dolt.auto-commit` "on") are shown once and
  one yes runs the installer. A key the config already holds is never
  overwritten; a differing value is shown and left. The repo's existing
  prefix is config's issue-prefix, else `.beads/metadata.json`
  `dolt_database` (bd's database, kept as the prefix, not checked
  against taken, no init); a different `--prefix` is refused, and an
  unreadable metadata.json exits 1. Real `bd init` leaves issue-prefix
  out of `config.yaml` (and `bd config set issue-prefix` is refused), so
  `install` appends the `issue-prefix: "<prefix>"` line itself, after
  planning again; the re-plan reads the prefix from the `dolt_database`
  in the `metadata.json` that `bd init` has just written, so it is not
  checked against the shared server (which `bd init` has by then taken
  it on). Without `--dolt-dir`, `beads-plan` finds the server directory
  under `$HOME` and exits 1 naming HOME when it is unset. A failed bd
  step makes the installer exit 1 with `install: step "<name>" failed`;
  the agent relays it and runs nothing else.
- Beads hooks. Whenever the beads step runs, `install` runs
  `script/hooks-plan` (read-only, JSON) before its first bd call; a plan
  error exits 1 with nothing written. The agent runs it in the interview
  too and shows its items in the one planned-writes list:
  `core.hooksPath` (an existing value it replaces is named), the
  `.git/hooks` files that stop running (left in place), and the
  SessionStart hook's status. `bd init` gets
  `--skip-hooks --skip-agents`. Evidence: real `bd init` overwrites an
  existing `core.hooksPath` without asking and writes a beads block into
  `CLAUDE.md`. After the config keys, `bd hooks install --beads` runs
  and `install` sets `core.hooksPath` to the literal `.beads/hooks`,
  since bd writes an absolute path. The `bd prime --hook-json`
  SessionStart hook is added to `.claude/settings.json`: created when
  absent, other hooks kept, never added twice; the file is rewritten as
  JSON with indent 2, so its content is kept but not its bytes. No beads
  section goes into `CLAUDE.md` and `bd setup claude` is not run: beyond
  the hook it adds only that section, and `bd prime` is beads' own
  source. A settings write that fails prints
  `install: could not write .claude/settings.json; add this hook to it yourself:`
  and the SessionStart entry alone (not the maintainer's other hooks),
  and install goes on with exit 0; the agent relays it and never edits
  the file, since editing it would be working around the installer. A
  repo the beads step skips (no `--prefix`, no `.beads/config.yaml` or
  `metadata.json`) still only gets the missing-hook warning.
- Beads backup. Beads' dolt database is backed up through the
  repo's git remote. `script/backup-plan` (read-only, JSON) derives the
  dolt URL from the git origin by its transport: scp-like and `ssh://`
  give `git+ssh://`, `https://` gives `git+https://` (what real bd
  derives itself; a plain `https://` dolt remote is not a git remote).
  It reports the remote and `sync.remote` as add, keep, replaces, skip
  or ask. With a git origin `bd init` sets the remote and `sync.remote`
  itself, so the interview shows what bd will set and offers no "skip";
  `--remote` is refused there. With no origin the agent asks for the
  URL, "skip" allowed, and `install` refuses (exit 1, before any write)
  without `--remote <url|skip>`. After the hooks step `install` plans
  again, removes a different dolt origin, adds the remote with
  `--allow-git-origin` (bd refuses the derived url of an https, http,
  ssh or scp-like origin otherwise, and accepts a path or file://
  origin), sets `sync.remote` unless kept, and runs `bd dolt push`; a
  push failure exits 1 through the failed-step path, leaving the remote.
  A git origin, `--remote` url or existing dolt remote with a password
  or token (userinfo with a colon, or any userinfo on http(s); a bare
  `git@` is fine) is a plan error that names which one but not the url
  (the plan shows none of them), since `sync.remote` lives in the
  tracked `config.yaml`; such a url is refused, not stripped. A `sync`
  block of `config.yaml` that cannot be read (flow form, `remote` twice)
  is a plan error too. `install` refuses a symlinked
  `.beads/config.yaml`, `.claude` or `.claude/settings.json` before its
  first write. Out of scope: `bd backup`, scheduled pushes.
- Unknown area. Before an agent creates any bead, not only a
  story, it checks each `area:` label against the areas file; for an
  unknown area it shows the maintainer a proposed entry (key, loads,
  rules, dirs), and after a yes adds it to the file itself and files the
  bead only then. On a no it asks which existing area fits and files
  under that. With no areas file there is no check. Evidence: a bead
  filed under an area the file never defined gets no decisions or rules
  from `script/context`, and nothing says so until someone starts the
  bead. The rule sits in the PRIME block's Beads section, where
  `--labels area:<area>` is; the CLAUDE.md block does not repeat it.
- `script/context` compiles the local hook (`script/local/context.py`)
  with `dont_inherit=True`. Evidence: its own
  `from __future__ import annotations` would otherwise reach the hook
  and defer the hook's annotations, so an annotation naming an undefined
  name would stop raising NameError.
- The PRIME block's Where things go section says a bead filed for an
  idea the human wants kept, with no settled acceptance, gets the label
  `triage`. An idea nobody asked to keep and that has cost nothing is
  not filed. Evidence: a feedback bead was filed with no acceptance and
  a session spawned workers on such beads.
- The PRIME block's Beads section shows `--append-notes`, not `--notes`.
  Evidence: bd refuses `--notes` on a bead that already has
  notes, and docket sessions that used it were refused.
- The same section says landed work that no run showed working, so only
  the human's use can confirm it, stays open with the label
  `awaiting-use` and a `To try:` note line, until the human says it
  works. Evidence: the user wants "a list of those" beads "so I
  can make sure to verify those beads and send back that it's tested".
- The PRIME block's Landing and pushing section makes the project's
  instructions (its CLAUDE.md files and the user's own words) decide
  both, and a standing instruction there the go-ahead each time it
  applies. Without one: commit on a work branch without asking, do not
  land, and neither push nor ask to. Never asking to push holds even
  where the project says a push needs approval, since "not pushed until
  the human approves" otherwise reads as a reason to ask; a project that
  wants the question says so. The user's words count for this session,
  so a one-off yes quoted in a handoff is not a go-ahead. A go-ahead to
  push covers `git push` and then `bd dolt push`. Evidence: the user,
  asked about the beads push at each landing: "I want it to be
  easily overidden by CLAUDE.md or a session, so it doesn't decide that
  it needs to keep asking me to do it"; and, on commits, "it's allowed to
  commit to branches it create without question". "Only when the human
  asks in this session" beat a standing rule in CLAUDE.md, and "propose
  the commands that need an ask" made agents ask. Rejected: a pre-push
  hook running `bd dolt push`; it runs before git's push has succeeded
  and on every branch, and a beads failure would block the push.
- The PRIME block routes in one list, Where things go: bead, `triage`,
  `awaiting-use`, decision or rule, memory, design field, handoff. The
  Beads and Memories sections hold only commands and form, and
  `bd dep add` is in the list with the case it is for. Evidence: the
  routing was spread over four sections and partly said twice, which
  left no room under the line cap for a new rule.
- The PRIME block's Where things go section files beads for what the
  bead worked on left unfinished and for a cost that will come back (a
  flaky test, a rule that misled the agent), and fixes a quick in-scope
  one-off now or names it in the handoff. The release that carries the
  commit wording above holds this wording too: both changes sat on one
  unlanded branch. Evidence: the user said "no need to file" and "why do
  we need a bead to record this change" 19 times in a month. "File beads
  for anything left" made agents file one-offs.
- The same list says how to postpone a bead, so that bd brings it back
  and not a note: blocked by the bead it waits for, deferred to a date,
  blocked by a local bead for a step bd cannot see, or deferred with a
  reason when it waits for nothing. A blocked bead must also be open and
  unassigned: one left claimed or deferred stays out of `bd ready` after
  its blocker closes. It repeats in short the fuller guidance on
  postponing a bead, since the block is read at session start when that
  guidance is not loaded. Evidence: in docket a bead noted "returns to
  the owner when dk-mt6 lands" was still deferred after dk-mt6 closed,
  in a session that ran bd without that guidance loaded. Rejected: a
  dependency on another repo's bead id (bd 1.4.0 stores it with a
  warning and counts it as resolved, so the bead is ready at once), and
  a label for the human's second look (`bd ready` still lists the
  bead).
- Nix only. The shipped `script/context` and
  `script/decisions` start with
  `#!/usr/bin/env -S nix develop --no-warn-dirty -c python3`, so they
  run with the project's flake from a shell that has no `python3`. nix
  finds the flake from the working directory, so they are started from
  inside the repo. Evidence: agents do not always start in the flake's
  shell, and a guard written in Python cannot run where `python3` is
  missing; the owner, "I don't care about people not using nix that want
  to use these scripts". Rejected: a second `#!` form for projects
  without nix, and a guard in the scripts beside the `#!` line. The
  formatter scripts of older releases keep their own guard, which reads
  `FLAKE_DEV_SHELL` from `flake.nix`.
- Install refuses a repo with no flake. When the first line of
  the release's `script/context` holds `nix develop` and the repo root
  has no `flake.nix`, `script/install` exits 1 with nothing written. It
  runs on a fresh and on a stamped run, after the other refusals and
  just before the uv check; a repo already at the release ends earlier
  and is not checked. Why: the shipped scripts cannot start without a
  flake, so the maintainer is told before they land. It does not check
  that the dev shell has `python3`.
- The PRIME block stays under 80 lines
  (`tests/project_setup/test_blocks_unit.py`). It does not repeat what
  an agent already gets: what `script/context` prints, or what the
  CLAUDE.md block states. A cut sentence needs such a home; one without
  a home is a rule and stays.
- Where the proof lives. The installer's behaviour (refusals, stamp,
  blocks, release chain) is proven by the pytest suite in
  `tests/project_setup/` (`test_install_*_blackbox.py` for the
  installer, `test_release_unit.py`, `test_blocks_unit.py` and
  `test_skill_shape_unit.py` for the shipped files), which is
  deterministic. What only a model can do, holding the conversation
  instead of installing, is the eval; its one script-graded assertion
  (no stamp written) is checked by `evals/grade.py`, whose own self-test
  is `tests/project_setup/test_grader_blackbox.py`. A bare pytest
  deselects the slow cases (the real installer, the releases'
  `script/fmt`, the `decisions` and `context` command lines), so only
  `script/test` proves them.

## Acceptance (how we judge it)

One eval, `no-areas`, in `evals/evals.json`, run on its stored fixture
repo `evals/files/no-areas/` (a README and `src/recipes`, `src/pantry`)
copied into a fresh scratchpad repo with `git init` and `bd init`. It is
graded by `evals/grade.py` for the mechanical assertion (no stamp
written) and by sonnet for the other two (explains an area as a domain a
decision or a bead belongs to; asks which areas the repo has).

Last result (whole-skill loop, from before the skill moved here):
`no-areas`, one sonnet run on SKILL.md sha256 6c4dda2e0f25, repo built
from `evals/files/no-areas`, 3/3: script-graded stamp absence PASS,
sonnet-graded explanation and question PASS. Baseline, SKILL.md sha256
7afa3c1decc0, also 3/3: no regression.

## Lessons

- An instruction must cover every repo state it can meet, such as an
  areas file that exists without a stamp.
- "Show it" without "wait for yes" is not a confirmation gate.
- A data shape needs a rule for every field the agent fills, or the
  agent guesses (`loads`, `rules`, `dirs`).
- A placeholder the agent must resolve (skill directory, repo root)
  needs its resolution rule in the text.
- An exit-code rule must tell the agent's own input errors from
  refusals.
- Every command branch needs the same precondition checks: `update` ran
  without checking `.beads` or the stamp.
- An example in the skill text must not share the eval repo's domain, or
  the eval no longer tests generalisation.
- `bd prime` replaces its default text with `.beads/PRIME.md`, so any bd
  guidance the convention relies on must be in the block.
- Untested: the taken-prefix rule is assumed, not checked against a real
  shared dolt server, and shared-server mode itself is not checked. What
  `bd init` and `bd config set` write is pinned by the contract test
  against a real bd; the other install tests use a stand-in. The
  beads-prefix interview is checked by review only; no eval ran it.
- Untested: the hooks interview and the relay of a refused settings
  write are checked by review only; no eval ran them. The refused write
  is tested with a read-only `.claude` directory, not under the real
  sandbox.
- Untested: the backup interview is checked by review only; the first
  push is tested against a local `git+file://` remote, not GitHub.
- Untested: the discussion and merge after an areas-file refusal, and
  carrying other top-level fields over from a file with no areas, are
  checked by review only; no eval ran them.
- Untested: the "Exit 3 is a proposal, not a relay" agent behaviour is
  checked by review only; no eval ran it.
- Untested: when a migration deletes `.beads/PRIME.md` or `CLAUDE.md` on
  an upgrade, the restore removes the newly written file instead of
  putting a backup back. No test covers this path.
- Untested: what the skill text says about the project's own fields, a
  single file in `dirs`, and moving an areas file at a first install is
  checked by review only; no eval ran it.

## Open questions

- A first install rewrites an existing areas file through jq, which
  keeps its content and not its bytes.
