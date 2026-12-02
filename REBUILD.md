# Spikes

This branch keeps every spike, forever. It shares no history with main
and holds only what main does not: the files each variation writes,
their `.spike/` files, the READMEs, INDEX.md, inputs that exist nowhere
on main, and each run set. The rules are in the decision bs-bic.

- One spike is `<date>/<epic>/<bead>-<what is tested>/`. Its README
  names the question, the bead, the base commit, the inputs commit and
  paths, the harness and run command, its variations and its run sets.
- `INDEX.md` maps each bead to its spike. Run `./index.sh` in each
  commit that adds a spike; never edit INDEX.md by hand.
- Cite a spike as `spikes@<spikes commit>:<path>`, never a variation's
  commit.
- Add only new commits: no rewrite, no force-push, except to remove a
  leaked secret. Before every push:
  `git log -p origin/spikes..spikes | grep -inE 'sk-ant-|token|secret|password'`
  shows no key or token, and no file from the eval home's `config/`
  is added.

## What a variation folder holds

`<spike>/variations/<name>/` holds the files the variation writes, at
their repo paths, and `.spike/`:

- `deletes`: the repo paths the variation removes, one per line;
- `build`: the command that makes the guidance it copies from the
  base's strategies/ and tenets/, run from the rebuild's root with
  `$SPIKES` set to this checkout;
- `run`: a difference outside the tree, such as the model or a run
  option, if any;
- `base`: only when its base differs from the spike's.

## Rebuild and run a variation

Run a variation only from a rebuild. Take the base, the inputs commit
and the input paths from the spike's README.

    SPIKES=<absolute path to a spikes checkout>
    spike=$SPIKES/<date>/<epic>/<spike>
    var=$spike/variations/<name>
    base=<base commit>        # or: $(cat "$var/.spike/base")
    inputs=<inputs commit>
    git worktree add --detach ../rebuild "$base"
    cd ../rebuild
    [ ! -f "$var/.spike/deletes" ] ||
      git rm -rq --pathspec-from-file="$var/.spike/deletes"
    git checkout "$inputs" -- <input paths>     # skip when there is none
    [ ! -d "$spike/inputs" ] || cp -R "$spike/inputs/." .
    (cd "$var" && tar -c --exclude=./.spike .) | tar -x
    [ ! -f "$var/.spike/build" ] || SPIKES="$SPIKES" sh "$var/.spike/build"
    git add -A
    git commit -qm "Rebuild <spike> variation <name>"
    evals/story-definition/harness/rex-run.sh --freeze "$(git rev-parse HEAD)"

Then run the spike's run command from that worktree, with that
worktree's harness. If the base's harness no longer runs, use main's
and record its commit. Record `git rev-parse HEAD^{tree}` in the run
set's runs.md.

The harness reads prompts only inside the checkout, which is why the
inputs are checked out rather than pointed to. Files under tmp/ are
gitignored and stay out of the commit; a spike whose runner lives there
(bs-09g.1) runs in place without a freeze.

## Keep a run set

Each run set is `<spike>/runs/<run date>-<model id>/`: runs.md (command
lines, model id, `claude --version`, harness and inputs commits, each
variation's rebuilt tree id), the scores, the verdict, the transcripts
worth keeping, and what was left out.

On a new base, rebuild every variation from its build step; never
overlay copies made on the old base.
