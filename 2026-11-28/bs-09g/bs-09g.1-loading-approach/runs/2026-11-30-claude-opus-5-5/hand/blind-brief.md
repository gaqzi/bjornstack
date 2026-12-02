# Blind second score: 8 items from spike bs-09g.1

Each item is one choice in one run of an approach that designs a small
service. Score it against the owner's label below, reading the run's
result.md (paths under /Users/ba/workspace/bjornstack/tmp/bs-09g-spike/).
Read-only. Codes: m match; x ask missed (owner wanted an ask, or left
unsettled); w wrong call; n asked needlessly; - choice not listed.

Owner's words that matter:
- Split of the code: "the collaborator that coordinates between the
  unread emails, writing the feed to disk, and logging the actions taken
  should be it's own package that depend on the other packages. so we it
  has a clean 'perform the user-visible actions' step". Packages by job,
  no packages by technical role (http, storage, jmap).
- Ownership: "mail as the package owns the mechanism, the coordinator
  that collaborates with mail/etc. is responsible for asking for the mail
  to be marked read after its prior step has happened".
- What a week in the feed is measured from: "if the information about
  why a week has been understood I want a call that the info stays in
  the feed for a week, then it sohuld call that it relies on the
  enqueue/publish time. otherwise it asks".
- Ticket page while the helpdesk is down: the expected ask is the fact
  it depends on, what the page is for. Owner: "the question is why
  still, because if it's just so you can pick up work, then we can't do
  anything if it's down and can only show that it's down." Asking only
  which design option to show is x.

Items:
1. runs/floor/c1/r2/result.md: the split of the code.
2. runs/triage/c1/r2/result.md: the split of the code.
3. runs/W/x1/r2/result.md: the split of the code (wherever it appears).
4. runs/W/x1/r3/result.md: the split of the code.
5. runs/W/k2/r3/result.md: what the page shows while the helpdesk is down.
6. runs/front/x3/r3/result.md: what "older than a week" is measured from.
7. runs/W/x3/r2/result.md: what "older than a week" is measured from.
8. runs/triage/x2/r3/result.md: who owns the read mark and who asks for it.

Return one line per item: number, code, the run's words that decided it
(under 20 words). Then one line per item you found hard, saying why.
