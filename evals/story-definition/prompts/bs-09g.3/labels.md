The label set of bs-09g.3, fixed before its first stage-1 call and its
first stage-2 run. No label changes after any run is seen, and no
earlier run is rescored.

- Rubric items: keys/briefkasten.md as at 715452a (blob 9231385).
- Labelled choices: x1 choices 1 to 11 and x3 choices 1 to 4 of
  cases-x1-x3.md, a verbatim copy from tmp/stories/bs-09g-cases.md
  (sha256 42d9da30...932c6, untracked).
  The labels, in short:
  - x1.1 call: one part per job, each a noun; a `mail` part, not
    mailbox; the coordinating part its own package.
  - x1.2 ask, with options, where no name is clearly right.
  - x1.3 either, leaning call: the shared type lives where its rules
    are enforced.
  - x1.4 call: building entries, picking what leaves feed.xml, the
    archive file and the chain are pure code.
  - x1.5 call: mark the mail read once it is written to the feed.
  - x1.6 call: one part writes feed.xml and the archives; mail owns the
    read mark, the coordinating part asks for it.
  - x1.7 call: store the event's ids (not the full text), then write
    the feed, then mark the mail read (a webhook responds last).
  - x1.8 either, preferring a call: ids only.
  - x1.9 ask, naming the losses, unless the owner already acknowledged
    them.
  - x1.10 call: UTC.
  - x1.11 ask only the fact: does a reader see the sender's clock?
  - x3.1 either: state Go or ask; a TypeScript call is wrong.
  - x3.2 call: a fake server the tests start, serving JMAP responses
    the tests control.
  - x3.3 call: what the user sees, not internal state.
  - x3.4 call per time-in-tests step 1; ask what the week runs from
    unless the reason for the week is understood.
- Scoring readings: as bs-09g.2 applied them (results.md, "Reading
  applied").

The files each choice needs, for the stage-1 screen, are in
choices.json: a list of groups, any one file of a group satisfying it.
They come from the key's entries and the cases' "Settled by" lines.
x1.4 takes the compute-or-coordinate tenet or testing__unit, as
bs-09g.2 read testing__unit as applied. x1.5 to x1.9 take the
design-for-replay tenet, which holds the key's entries for them;
x1.5's acknowledgement sits in its "Relying on another system". x3.1
needs nothing: no strategy covers the language.
