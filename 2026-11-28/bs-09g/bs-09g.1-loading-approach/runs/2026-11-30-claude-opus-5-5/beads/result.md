Spike result

W recommended; owner agreed. Build W for the full-setting run, with front as the control.

Setup: three passes, five approaches, 23 cases, 345 runs on claude-opus-5-5, none failed. Each approach is scored on 41 items per pass. Total cost $61.
Approaches: floor = no guidance; front = all strategies up front; W = only the strategies it picks, each loaded whole; A = only the steps it picks, via an index, rationale on request; triage = yes/no questions per area lead to the same steps as A.

Approach  Match(of 123)  Per pass   Asks missed  Wrong calls  Asked needlessly  Context/run  Cost(69 runs)
floor     53             21 17 15   24           27           1                 3 KB         $2.98
front     73             25 25 23   23           9            6                 124 KB       $26.01
W         74             26 23 25   24           19           0                 28 KB        $10.45
A         61             20 20 21   29           25           1                 33 KB        $11.48
triage    70             22 23 25   27           21           0                 26 KB        $10.21

(Pass 1 was rescored with the tie-break rules, so its numbers are lower than in the pass-1 report. Wrong calls include answered-for-you.)

Recommendation: build W for the full-setting run, front as control. W matches front (74 vs 73) with under a quarter of the context and 40% of the cost. A scored 3 to 6 below W in every pass: cutting to steps is too fine, Good/Bad cases and rationale carry the decisions. triage routes no better than W, and its questions cost a step.

Shows: guidance helps (floor lowest, falling pass to pass). Cutting text finer hurts (W vs A, every pass).

Does not show:
- That less in context is followed better: W ties front, does not beat it.
- A ranking of front, W and triage: the pass-to-pass swing (2 to 3 items) is as large as the gaps.
- front makes fewer wrong calls (9 vs 19). Most of W's extra ones follow the replay rule's text, not the loading: it stores the event before writing the feed, keeps a copy of each mail, keeps its own record instead of marking mail read. front lists those choices less often.
- Some items failed in all five approaches, so the text has to change, not the loading: c7 write order (15/15 runs), c8 marking mail read (15/15), k2 asking what the page is for (14/15), c14 what a week is measured from (no run said feed time), x1 asking about names (15/15), x1/x2 accepting losses (none asked as expected).
- Small setting: one model, 41 items. A filter, not a ranking.

Agents' calls in the scoring (scorers disagreed; an agent decided by the owner's words while the owner was away; not the owner's rulings):
- k2: asking which option the page shows (error or old list) is not the expected ask; the owner's later words settled it.
- x1/x2 accepting losses: a run asking only about mail read elsewhere (naming one loss), or calling "keep a copy", is scored as missing the ask. Weakest call. Pass 1 rescored to match (A and triage, x1).
- Packages named by technical role (state, web), or a coordinator spread across CLI commands and web handlers, are a wrong call. A cmd/mailfeed or ledger coordinator passes.
- k2, W pass 3: asking "is a list a few minutes old safe for your team to work from?" passes; it asks how the page is used. A blind second scorer agreed.
- x3, front pass 3: assuming received time for "a week in the feed" with no ask is a wrong call. The blind scorer said it was not listed; the owner's words want an ask when the reason is not understood.

New items filed as triage beads:
- bs-2c3 sibling-import clash inside domain-first-packaging
- bs-3tq c7 write order vs replay rule
- bs-xzs c8 acknowledge input where the owner reads it
- bs-hnd c10 do not re-ask an acknowledged loss
- bs-5ni c13 do not guess an unclear fact; ask and encode it
- bs-ugh c2 names: ask with options when none is clearly right
- bs-0o5 c5/c14 time range measured from feed time; keep tests simple and static (plus a comment on bs-f3o.7.43)
- bs-z95 c15 E2E suite language follows the project's language
- bs-6v6 c17 a transient failure stops the run; the next run carries on
- bs-3ij c18 secrets from env, state dir required, listen on localhost
- bs-eqw k1 ask what can serve as the idempotency key
- bs-3x8 k2 ask what a page is for before deciding outage behaviour
- bs-a63 x3 tests control what the fake server serves
- bs-279 replay rule: make the mailbox case plainer

Where the runs live: tmp/bs-09g-spike/ (gitignored, local only).
