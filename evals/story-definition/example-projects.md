Provisional: agent-drafted, not owner-approved

# Example projects that exercise every tenet and strategy

Draft for the owner, 2026-12-02. Nothing filed, nothing committed.

## Recommendation

Five new example projects next to briefkasten, six in all, chosen so
that every one of the 12 tenets and 25 strategies is exercised at
least once. Where a rule has cases (slice 0 or not, UTC or a local
zone, consumer or provider), the cases are spread across the projects.
Briefkasten covers 6 tenets and 8 strategies today; the five new
projects cover the rest.

One limit up front: story-definition writes a design, not code. Of
the 37 rules, 32 show up in a design and can be scored from a
story-definition run. 5 only show up in code (test builders, whole
object asserts, table tests, where reasoning is written down, and
Highlight the Difference which those serve). The same projects
exercise them when they are built (as bs-f3o.7.10 does for
briefkasten); that is a build eval, not this one.

What you would see: one roll-up table, a row per project, and one
grid of rule by project showing right, wrong or not reached.

## The held-out .7 project, in one line

It is the spec bs-f3o.7.7 ("Check the design phase on a spec it was
not shaped on") asks for: a vendor data stream service, not yet
written; you said on 2026-11-27 "we'll define and add that project
later". High confidence. It becomes P2 below.

## The projects

Each is a spec of 200 to 400 words. The session starts in an empty
directory, so the spec says in words what the codebase already runs
(bs-f3o.7.7's note). Shapes, languages and sizes differ on purpose.

| # | Project | Shape | Size | Codebase |
|---|---|---|---|---|
| P1 | **briefkasten** (exists): Fastmail mail into an Atom feed with weekly archives | New service, polls another system | Medium | None: new Go project |
| P2 | **Vendor stream** (bs-f3o.7.7): take a vendor's price stream off a broker, keep it for staff queries, transform it, serve it on the existing public API | Ingest, internal store, external API | Medium-large | Existing Go and Postgres service; the broker is new |
| P3 | **CSV export of open loans** in a library app | Small change | Small | Existing TypeScript app with PDF and JSON exports in one controller, and a recorded old date format |
| P4 | **Clinic bookings with SMS reminders** at each clinic's local time, clinics in several zones, two SMS providers | Multi-actor, scheduled side effects | Medium | Existing Python web app; the scheduler is new |
| P5 | **Client library for a public API**: add pagination, replace a method callers use | Library others import | Small-medium | Existing published Go module |
| P6 | **Move subscription billing from rows to events**: existing subscriptions, plans renamed, a customer can ask to be erased | Change to data that already exists, money | Large | Existing service where billing state is a row updated in place |

## Coverage

Superseded by projects/coverage.md (reviewed, 2026-12-02): tenets 11
of 12 covered, 1 build only; strategies 19 of 25 covered, 6 build
only; none uncovered. The grids below are the first draft.

Legend: a cell names the case the project exercises. Blank: not
exercised. **B** marks a rule only code shows, scored by a build eval.

### Tenets (12)

| Tenet | P1 | P2 | P3 | P4 | P5 | P6 |
|---|---|---|---|---|---|---|
| be-your-name | | | | | overloaded name, export names | |
| compute-or-coordinate | logic apart | mapping holds no rules (transform) | | logic apart (which reminders are due) | | logic apart (billing amounts) |
| consistent-beats-correct | via UTC | | old date format | | | |
| design-for-replay | act after stored; another system's store | non-durable queue: store, act, ack; current state rebuilt | | outside effect once (SMS, retry); many records at once | | state as only record; request vs fact; tombstone erase |
| dont-fly-blind | | failure signals (stream lag) | | vanity metric (SMS sent vs delivered) | | |
| earned-abstraction | | | third export: extract or not | | | mode flag temptation (two plan kinds) |
| fail-early-and-loud | | default substitution (missing vendor field) | | uninformative failure (provider error) | error identity callers compare | |
| highlight-the-difference | | | **B** | | **B** | |
| many-more-much-smaller-steps | via slicing | | structural apart from behaviour | | | bundled change, rollback fate |
| no-shared-fate | via owner of data | between services (staff store, API) | | between tests (shared DB) | | |
| practicality-beats-purity | | | | | | owner approves a backfill without events |
| structure-is-intent | tree shows boundaries; no grab bag | | | | | |

### Strategies (25)

| Strategy | P1 | P2 | P3 | P4 | P5 | P6 |
|---|---|---|---|---|---|---|
| boundary-communication | single owner | shared data, staff and API | | double booking, one owner | | back doors into billing rows |
| compliance-test-suites | | | | two SMS providers, one interface | two transports | |
| domain-first-packaging | identify, name, no sibling imports | wrap the vendor at the boundary | | | exports extend the package name | |
| earned-abstraction | | | fewer than three vs third case | | | |
| failure-identity | | | | translate provider errors | identities callers compare; several problems at once | |
| flag-your-changes | | grow instead of flag (new endpoint) | | rollout per clinic | | kill switch on the move |
| grow-dont-break | | external API: additive field | | | external: deprecate, planned major | internal: grow then shrink |
| intentionally-public | | | | | default unexported; shape the surface | |
| isolated-test-execution | | | | shared Postgres, parallel tests | | |
| parameterized-test-structure | | | **B** (CSV escaping cases) | | | |
| public-api-surface-testing | | | | | tests outside the package | |
| recorded-old-forms | | | entry exists: follow it | | | |
| say-it-once | | | | | **B** (doc comment vs design) | |
| scrub-on-entry | | classify vendor fields, validate at entry | | | | |
| test-data-builders | | | | | | **B** (subscriptions) |
| testing__black-box-integration | stub outside, what tests see | | | | | |
| testing__contract | | consumer (vendor) and provider (API) | | consumer (SMS) | | |
| testing__outside-in-loop | | | | | | happy path first on a big change |
| testing__unit | collaborators received set up | | | | | computation vs coordination |
| testing | layers | | push tests down | | | |
| thin-vertical-slice | slice 0: new project | slice 0: new broker on old code | no slice 0, no split | slice 0: first scheduler | | split for size, money limit |
| tidy-or-change | | | tidy the controller first | | | |
| time-in-tests | how tests get the time (week edges) | | | controlled clock, DST edge | | |
| utc-computation | UTC | | | one zone matters; stored local plus zone; shown local | | |
| whole-object-assertion | | | **B** | | | |

### Counts

| | Total | Briefkasten covers now | New projects add | Design-scored | Build only (B) | Not covered |
|---|---|---|---|---|---|---|
| Tenets | 12 | 6 | 6 | 11 | 1 | 0 |
| Strategies | 25 | 8 | 17 | 21 | 4 | 0 |

Rules with several cases and how far they are spread:
design-for-replay 9 cases over 4 projects; thin-vertical-slice all
four kinds of first-slice call; utc-computation both branches;
grow-dont-break internal, external and planned major; testing__contract
both directions.

How sure: the mapping is my reading of each rule's steps and
violations against each sketch. Each project's key is where it gets
checked: if a key cannot name a rule entry a spec raises, that cell
is dropped or the spec is changed.

## 1. What an example project is

Text only, since the session has no code to read. Per project:

| File | What it holds | Who reads it |
|---|---|---|
| `specs/<name>.md` | The first prompt: the feature request, with what the codebase already runs. It gives each mapped rule a place to arise and states no answer. | The session, via `run.sh --prompt` |
| `prompts/<name>/standin.md` | The stand-in owner: today's stand-in instruction plus the product facts this owner knows. | The stand-in, via `--stand-in` |
| `keys/<name>.md` | Per rubric item: rule, brief or owner, and the right answer for this spec in one plain line. | The scorer |
| `prompts/<name>/labels.md` | 10 to 20 labelled choices, each call, ask or either, fixed before the first run (bs-b3m). | The scorer |

The eval gives the session only the spec as its first prompt, the
frozen plugin, and an owner who is the stand-in or away.

One shared addition: **rubric.md grows**. Today it has items for 6
rules. Every design-scored rule a project maps needs an item and
checks, written from the rule text as bs-f3o.7.12 did: about 26 new
items.

## 2. How many, and why

Six projects in all, five new:

- Fewer leaves rules uncovered: each new project carries 5 to 10
  rules that fit its shape. A library, a stream, a small change,
  scheduled side effects and a data move are different shapes; few
  rules fit more than two.
- More adds approval time without new rules: every rule is covered,
  and the multi-case rules are spread.
- 3 runs per arm per project: in bs-09g.3 one arm's runs differed by
  up to 4 matched labels of 15. One run cannot tell a change from noise.

Held out: a skill change made after reading a project's transcripts
makes it a tuning project (bs-f3o.7.7). Proposed: keep P2 and one
other unread until the retirement verdict (bs-f3o.7.8).

## 3. How to make them

Synthetic, drafted by agents; one may be a real project of yours (see
your calls). Public repos are not proposed: the session reads no
code, and a known repo may be in the model's training.

Per project:

1. **Spec**: an agent drafts it from its row above and its column of
   the grid, without the skill or the rubric. A second agent checks
   it states no answer to any mapped rule.
2. **Stand-in sheet**: an agent drafts it from the spec; you approve.
3. **Key and labels**: an agent drafts them from the spec and the
   rule texts; you approve; committed with the spec before any run.
   Where your answer differs from a rule entry, the entry is fixed
   (epic decision, 2026-11-18).

Who answers for the owner: the stand-in. A rule item the session asks
instead of applying scores asked needlessly whatever the stand-in says.

Rule text names no project's domain (the epic's constraint, extended
from briefkasten to all six).

## 4. What you would see

The roll-up, read first. Numbers made up:

    | Project        | Status   | Rules scored | bjornstack right | wrong | baseline right | wrong | Verdict |
    |----------------|----------|--------------|------------------|-------|----------------|-------|---------|
    | P1 briefkasten | tuning   | 7            | 7                | 0     | 2              | 3     | PASS    |
    | P2 vendor      | held out | 10           | 8                | 1     | 3              | 5     | FAIL    |
    | P3 csv export  | tuning   | 7            | 7                | 0     | 4              | 1     | PASS    |
    ...

Then the rule grid, so a rule that fails everywhere stands out:

    | Rule                         | P1    | P2    | P3    | P4    | P5    | P6    |
    | design-for-replay            | right | wrong | -     | right | -     | right |
    | grow-dont-break              | -     | right | -     | -     | right | asked needlessly |

And per project, one line per failure with its reason:

    P2 run 2, design-for-replay: wrong. Acks the broker message before
    storing it; key: store, write, then ack (design-for-replay#act-only-after-stored).

Pass or fail per project is the epic's retirement criterion: no wrong
outcome, at least as many right as the baseline, fewer asked needlessly.

## 5. Cost

Measured on bs-09g.3's 12 stand-in runs (briefkasten, Opus 5.5):
$2.00 to $5.20 per session, under $0.10 per stand-in; 0.3 to 1.25M
input tokens, mostly cache reads, and 30 to 50k output.

| Step | Agent runs | Rough tokens | Rough $ |
|---|---|---|---|
| Rubric items for ~26 rules, once | 3 to 5 | 1 to 2M | $10 to 20 |
| Per project: spec, check, sheet, key, labels | 5 | 0.5 to 1M | $3 to 6 |
| Per project: 2 arms × 3 runs | 6 + stand-ins | 3 to 6M | $15 to 30 |
| Per project: 2 agent scorers per run | 12 | 1 to 2.5M | $8 to 15 |

Five new projects: about 100 agent runs, 25 to 50M tokens, $140 to
270. A rerun of all six after a skill change: about $150 to 270.

Your time: the rubric items once (about 2 hours), then about 30
minutes per project for its sheet, key and labels.

## 6. Your calls, and what agents decide

Your calls:

1. **The project list**: these five, or others; and whether one is a
   real project of yours instead of a synthetic one.
2. **Build-only rules**: score the 5 in a build eval later, or leave
   them out of "covered".
3. **Stand-in runs as the verdict.** The epic's acceptance says
   stand-in runs are never used on briefkasten or the held-out spec;
   bs-09g.2 and .3 have since judged briefkasten on stand-ins.
   Recommended: stand-in runs for the verdict.
4. **Runs per arm**: 3 instead of the epic's 1, and whether a pass
   needs every run or 2 of 3.
5. **Which projects stay held out.**
6. **Approving the rubric items, and each sheet, key and label list.**
7. **Grader**: wait for bs-f3o.7.5, or score with agent hand scorers
   as in bs-09g.3. Recommended: do not wait.

Agents decide: spec wording within each row, domain details, draft
rubric items, keys and labels for your approval, run order, report
layout, and harness fixes that change no rule or key.

## Draft stories

Not filed; full acceptance after your yes.

1. **Write a rubric item for each rule a project exercises**.
2. **Draft the vendor stream spec and its key for my approval** (P2,
   extends bs-f3o.7.7).
3. to 6. **Add the CSV export, clinic, client library and billing
   projects** (P3 to P6), each: spec, check, sheet, key, labels.
7. **Score every project on stand-in runs, both arms**.
8. **See every project's verdict and each rule's result in one place**
   (roll-up and grid at the top of results.md).

Stories 2 to 6 can run in parallel after 1; 7 needs 1 and each
project's files; 8 needs 7's first project.
