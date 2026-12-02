I'm deciding this myself (CALL): use UTC.

The project's rule on time zones (`utc-computation#utc-unless-one-zone-matters`) says to use UTC whenever you turn a time into a date or week. The only exception is when a particular person's or place's clock is the whole point, so someone in another zone would need a different answer.

That exception doesn't apply here:

- **The week is a filing label.** It decides which `archive-<ISO year>w<ISO week>.xml` file an entry goes into and what week `feed.xml` covers. It isn't something the owner reads against their own clock.
- **The feed reader hides it.** It follows the `prev-archive` links and shows each entry by its own timestamp. The owner never sees which file an entry sits in.
- **The cutoff doesn't depend on a zone.** "Older than 1 week" is a length of time, so it comes out the same in every zone.
- **Nothing needs a local clock.** The owner named no requirement that depends on one, so a zone setting would only add something to configure and test.

The rule also forbids the third option the question leaves open: letting the zone of the machine the service runs on decide the week.

```
CHOICE 1: Clock for ISO week bucketing
VERDICT: CALL
DECISION: (a) UTC. The ISO week for archive file names, for which archive an entry goes to, and for the week feed.xml covers is worked out in UTC, never from the server's zone. There is no time-zone setting.
CITES: utc-computation#utc-unless-one-zone-matters
WHY: The week only labels files in the archive chain, which the feed reader follows by links while showing each entry's own timestamp, so nobody reads it against their own clock. The one-week cutoff is a length of time and doesn't depend on a zone, so the rule's default of UTC applies.
```
