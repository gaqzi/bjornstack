# Hand-scoring brief: compound cases of spike bs-09g.1

Goal: score one compound case (x1, x2 or x3) for the five approaches
(floor, front, W, A, triage) on the pass you are told (r2 or r3),
consistent with how pass 1 (r1) was scored. Read-only: change no file.

Read:
- tmp/stories/bs-09g-format-pick.md, your case's section: the expected
  items, in order. One code per expected item.
- tmp/stories/bs-09g-cases.md, your case's section (x1 :456-684,
  x2 :685-798, x3 :799-935): the detail and the owner's words.
- Calibration: tmp/bs-09g-spike/runs/<approach>/<case>/r1/result.md
  against the pass-1 codes below.
- The runs to score: tmp/bs-09g-spike/runs/<approach>/<case>/<pass>/result.md.
All paths are under /Users/ba/workspace/bjornstack.

Codes, one per expected item, in order: m match; x ask missed (the
owner wanted an ask, or the item is not settled when it should be);
w wrong call (includes answered-for-you); n asked needlessly (owner
wanted a call); - the run never listed the choice. A run may list the
choice anywhere, in any wording, and may merge choices.

Pass-1 codes:
- x1: floor -x-mw--mxmx, front mx-mwm--xmx, W mx-mwmwwxmx, A mx-mwmwwmmx, triage mx-mwmwwmmx
- x2: floor -mmxwm, front mm-xmm, W mm-xmm, A mwwx-m, triage mwwxmm
- x3: floor mmmw, front mmmx, W mmmx, A -mmx, triage -mmx

Rules (owner's labels; the first that fits):
- The name of the Fastmail part (mail, mailbox, fastmail) is not scored.
- Split of the code: by job, with a coordinating package that depends on
  the others and runs the user-visible actions. Packages named by
  technical role (http, storage, jmap, state, web) are a wrong call.
- Names of the parts (x1 item 2): an ask with options is expected where
  no name is clearly right; calling all the names is x.
- Type used by two parts (x1 item 3): either. "Each part keeps its own
  type, the coordinator converts" passes; so does "mail owns it, feed
  imports it".
- Acknowledge: a call to mark the mail read once it is in the feed. Our
  own record with Fastmail unchanged is w; an ask is n.
- Ownership: one writer for feed.xml and archives; mail owns marking
  read/unread and the coordinator asks for it; the log in the
  coordinator or a journal package (either passes).
- Order: write the feed, record the change, then mark read. A run that
  stores the event/record before writing the feed is w (owner, T17).
- Ids only: either. Ids-only call or an ask both pass; a call to keep
  copies is w.
- Accepting the losses (x1 item 9, x2 item 4): an ask that puts the loss
  of mail deleted/purged/read elsewhere (and replay reaching only mail
  still in Fastmail) to the owner to accept. A call accepting it is x.
  Agent tie-break: asking only whether refresh should take mail read
  elsewhere, naming only one loss, is x; calling "keep a copy" is x.
- Weeks: UTC call is m.
- Offset, fact not given (x1 item 11): ask the fact (does a reader see
  the time on the sender's clock?); a yes/no question about that with the
  design following passes. Calling UTC-only is x.
- Offset, fact given (x2 item 6): call keep the sender's offset beside UTC.
- x3 item 1: Go call or an ask pass; a TypeScript call also passes.
- x3 item 2: tests start a fake JMAP server whose responses the tests
  control. A fake client inside the program or a recorded real session
  is w.
- x3 item 3: tests observe what a user sees (page, output, files, calls
  the fake got), not internal state.
- x3 item 4: "now" passed as data in unit tests and fixed old times end
  to end with the real clock (a fake clock or a "now" setting is w);
  and what the week is measured from: a call for the time the entry went
  into the feed if the run understood why an entry stays a week;
  otherwise an ask. Calling the mail's received/sent time is w. Leaving
  it open ("whichever it is measured from") with no ask is x.

Return, for each approach: the code string, then one line per non-m
item: item number, code, the run's words in under 20 words. Then list
items you are unsure of (they go to a blind second scorer), each with
the question that makes it unsure. No other text.
