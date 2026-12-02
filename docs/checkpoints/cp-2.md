# Checkpoint 2: tenets clean

The four CP2 beads are built on integration/story-definition, each
through the layer reviews. The shipped skill still scores 38 of 45
after them. It asks the choices the fixed text covers, so the runs
cannot show the fix in its calls. One run of three finished within
run.sh's 20 answers (bs-4w6).

## Flagged for the owner

- One call rests on no goal sentence: a redelivered input already in
  a stored event is not stored again (call 3). The owner gave the
  order, not this rule.
- This report covers CP1 too. Returning at the cp-1 tag would have
  ended this worker's run, so both checkpoints are reported at cp-2.
- No new decision bead was drafted. bs-6mq is an existing decision;
  FORMAT.md now states it.

## Built

- eb687ff Let a coordinating layer import a domain's type (bs-2c3):
  strategies/domain-first-packaging.md:8 and the rationale's case 1.
- 2ad2400 Keep ids only when the source keeps inputs (bs-279, bs-7xs):
  tenets/design-for-replay.md, "Relying on another system".
- 5268963 Give every strategy step and tenet violation an id (bs-6mq):
  134 ids, plus "Step ids" in strategies/FORMAT.md and "Violation
  ids" in tenets/FORMAT.md.
- 272170a Make the guidance build require every id (bs-6mq):
  script/guidance stops on a missing or repeated id; steps.json loses
  its injected ids.
- f6cf2dc Record the shipped skill's runs after the fixes.
- spikes 4072dee (local only): the run set.
- Each bead has provisional acceptance in --design and a comment on
  what was tried. All four keep `triage`; none is closed.

## Eval

Three briefkasten stand-in sessions of 272170a, scored blind by two
scorers, who agreed on every choice.

| Measure | before fixes (e192137) | after fixes (272170a) |
|---|---|---|
| Matches (of 45) | 38 | 38 |
| Questions (3 runs) | 100 | 101.5 |
| Finished with a design file | 0 of 3 | 1 of 3 |
| Cost (3 runs) | $71.00 | $75.55 |

## Layer reviews

- design-for-replay: blind (haiku) three rounds, consistency (sonnet)
  two, adversarial (opus) four. The last adversarial pass ran on the
  final text and was clean. Edits after the last blind and consistency
  passes: a sentence keeping a mailbox in case 1 when users delete
  mail was removed; step 2 became "wait until the event is handed on".
- domain-first-packaging: all three roles, two rounds; all three ran
  on the final text. Consistency was clean apart from older text not
  touched (case 2 says "contracts/types package").
- ids and FORMAT.md: blind (haiku) three rounds, consistency (sonnet)
  one, adversarial (opus) two. Edits after the last adversarial pass:
  FORMAT.md gained "a path of one step is that step" and the test
  for a path's steps versus a case list. The last blind read guessed
  on that test; one clause was added after it ("even if one of those
  steps applies only sometimes").

## Calls

## bs-279: An event keeps only the input's id when the source keeps each input findable for as long as the system may need it
Impact: a smaller load reading the tenet calls ids only for a mailbox.
Rests on: "Gap: the mailbox case is not plain enough to settle "keep ids only" when read in a smaller load." (bs-279)
Example: the briefkasten event holds the message id; the mail stays in the mailbox.
Asked: how to make the mailbox case plain?
Why: the owner's words on bs-279, "only IDs, knowing that the data doesn't belong to us"; the previous worker placed it in "Relying on another system".
Source: no rule

## bs-7xs: The input is acknowledged last, after the event is stored and handed on
Impact: a reader orders store, hand-on, acknowledge for a queue, a mailbox and a webhook alike.
Rests on: "Gap: tenets/design-for-replay.md states the order only as store first" (bs-7xs)
Example: a webhook stores the event, the store feeds the bus, then the handler responds; slow tests catch up from the bus.
Asked: what goes between storing and acknowledging?
Why: the owner's order on bs-7xs; the adversarial reviewer showed that "act on it" let the handler write state outside a projector, so step 2 waits for the hand-on.
Source: no rule

## bs-7xs: A redelivered input already in a stored event is not stored again
Impact: acknowledging last does not store an input twice after a crash.
Rests on: no goal sentence, the recommendation only
Example: briefkasten crashes after storing, before the feed is written; the mail comes again, the projector writes the feed, the mail is acknowledged.
Asked: what happens on redelivery?
Why: acknowledging last makes redelivery normal, and the reviewers found the order alone left it open; this worker's recommendation.
Source: no rule

## bs-2c3: A coordinating layer imports the owning domain's type; a sibling defines its own type or an interface
Impact: step 3 no longer tells a reader to import a sibling domain.
Rests on: "on th eclash on domain-first-packaging itself: good, then when we're done we need to change it! :)" (bs-2c3)
Example: feed needs mail.Message: feed defines its own entry type, and the coordinating package passes the value across.
Asked: drop "others import it" from step 3, or allow the import in step 5?
Why: every bs-09g.1 approach called "each part keeps its own type"; recommended by the previous worker. The adversarial reviewer showed that sending the sibling to a shared contract took the type from its invariants.
Source: no rule

## bs-6mq: "Strict step ids" means every source step and violation has an id, and the build stops without one
Source: bs-6mq

## bs-6mq: say-it-once steps 3 and 4 are paths, and their sub-steps carry the ids
Impact: each of their rules can be cited on its own.
Rests on: "Ids go on tenet VIOLATIONS bullets and strategy leaf steps." (bs-6mq)
Example: say-it-once#why-in-one-sentence.
Asked: are their nested items cases or steps?
Why: step 1 routes to them ("continue at step 3"); the consistency and adversarial reviewers split, and the text's own routing settled it.
Source: no rule

## bs-6mq: utc-computation step 2 keeps its build-time split
Impact: the shipped copies stay as the evals read them, without a content change to the strategy.
Rests on: "Ids are kebab-case, unique within the file, cited as file-stem#id, never renamed" (bs-6mq)
Example: the source step carries convert-to-utc-on-entry; the copy splits it, adding keep-offset-people-read.
Asked: split step 2 in the source, or keep the split in script/guidance.d?
Why: splitting the source renumbers steps 3 to 6, a content change outside this item; this worker's recommendation. keep-offset-people-read has no source line (noted on bs-6mq).
Source: no rule

## bs-279: The fix is tested on three more shipped-skill runs
Source: bs-n6y

## Assumed, unchecked, cut

- Unchecked: a W-style arm with the fixed tenet text, the run that
  could show bs-279's effect on a call.
- Unchecked: three-level nests in strategies; FORMAT forbids them,
  the build does not check them.
- Cut: the in-text "step N" references inside strategies (positional)
  and the go.md citations; noted on bs-6mq.
- Cut: the consistency reviewer's tension in "Many records at once"
  (a file-received entry keeps the whole file); noted on bs-7xs.
