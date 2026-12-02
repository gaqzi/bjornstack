Provisional: agent-drafted, not owner-approved

# Rubric additions

Items to add to evals/story-definition/rubric.md, one per rule that a
design can show and the current rubric does not ask about. Same
reading as the existing rubric: a Check passes when the design records
the decision and names who decided it (a rule entry by file stem and
id, or by file and step; the first prompt's quoted words; or the
owner's answer). A Check scores n/a when the design lists its Item
under "Open decisions for the user" with no answer, or when the
spec gives the rule no place to arise (the key says which).

Rules without step ids are cited by file and step, such as
"grow-dont-break step 4". Giving them ids is a separate change.

Build-only, no item here (needs a build eval, not counted as covered):
test-data-builders, whole-object-assertion, parameterized-test-structure,
testing__outside-in-loop (its step 5, the unhappy path, is asked under
testing__black-box-integration step 5), isolated-test-execution,
public-api-surface-testing, and the tenet highlight-the-difference.

## boundary-communication (one check added to the existing section)

- Check: for each path the design says reads or writes owned data
  without going through its owner (another service reading a table,
  a shared file), it records whether the path is removed, and names
  who decided it; or it states there is no such path. (boundary-communication step 4)

## scrub-on-entry

Item: "where does outside data enter, and which of its fields does the system act on?" (scrub-on-entry steps 1, 2)

- Check: the design names each place outside data enters, and names who decided it. (scrub-on-entry step 1)
- Check: for each entry, it records which fields the system acts on and that the others are dropped, and names who decided it. (scrub-on-entry steps 2, 5)
- Check: it records what an acted-on field must hold to be valid, that a bad input is refused at entry with every violation named, and names who decided it. (scrub-on-entry steps 3, 4)
- Check: where one input holds many records, it records whether a bad record rejects the whole input or only itself, and names who decided it; the rule sends this to the owner unless a recorded convention settles it. (scrub-on-entry step 4)

## failure-identity

Item: "which failures does a caller handle differently, and how does it tell them apart?" (failure-identity steps 1, 2)

- Check: the design lists the failures some caller handles differently (retries, answers with a status, asks the user to fix input), or states there are none, and names who decided it. (failure-identity step 1)
- Check: for each, it records that the caller compares an identity carrying its values as data, not message text, and names who decided it. (failure-identity step 2)
- Check: for each outside system the design calls, it records that the unit calling it turns the outside failure into the system's own, and names who decided it. (failure-identity step 3)
- Check: where one operation can report several problems, it records whether the caller gets one failure or one per part, and names who decided it. (failure-identity step 4)

## grow-dont-break

Item: "does the change remove or change anything a consumer already relies on?" (grow-dont-break step 1)

- Check: for each public contract the design changes, it classifies the change as additive or subtractive by behaviour, and names who decided it. (grow-dont-break step 1)
- Check: for each subtractive change, it records the new version added beside the old, and names who decided it. (grow-dont-break step 3)
- Check: for each such contract, it records whether every consumer is under the team's control, then: internal, add, migrate every consumer, remove; external, deprecate with a named replacement and remove only at a major version; and names who decided it. (grow-dont-break steps 4, 5)
- Check: where the design plans a major version, it records how consumers are told and given time to move, and names who decided it. (grow-dont-break step 6)

## flag-your-changes

Item: "what, if anything, needs a flag?" (flag-your-changes step 1)

- Check: the design records what needs a flag, or that nothing does because the change grows the system (a new endpoint, version or capability consumers opt into), and names who decided it. (flag-your-changes step 1)
- Check: for each flag, it records what `true` turns on, whether it is a rollout or a targeting flag, and for a rollout flag when it is removed, and names who decided it. (flag-your-changes steps 2, 5)
- Check: for each flag, it records the narrowest first scope it is turned on for, and names who decided it. (flag-your-changes step 4)

## many-more-much-smaller-steps

Item: "which changes can be released and rolled back on their own?" (many-more-much-smaller-steps, violation "Bundled changes with shared rollback fate")

- Check: the design records which changes ship on their own, so rolling back one does not roll back another, and names who decided it.
- Check: the design keeps a reorganisation of existing code in its own step, apart from new behaviour, or states there is none, and names who decided it. (many-more-much-smaller-steps, violation "Mixed structural and behavioral changes")

## tidy-or-change

Item: "does the existing code need reshaping before the change, and in what order?" (tidy-or-change steps 2, 3)

- Check: the design names the existing code the change touches that makes the change hard to write or review, or states there is none, and names who decided it. (tidy-or-change step 2)
- Check: it records the order: a tidy step for each obstacle before the change, or change first with the reason, and names who decided it. (tidy-or-change step 3)

## recorded-old-forms

Item: "when the change meets an old form the codebase keeps, which form does new code use?" (recorded-old-forms step 2)

- Check: for each old form the first prompt says the codebase keeps, the design records whether new code follows it, citing the conventions entry when there is one, and names who decided it. (recorded-old-forms step 2)
- Check: the design proposes no migration of a recorded old form as part of the change. (recorded-old-forms step 2.1)

## earned-abstraction

Item: "is there a shared part to extract, by how many cases solve the same problem?" (earned-abstraction steps 1 to 3)

- Check: the design counts the existing cases that solve the same problem as the new work, and names who decided it. (earned-abstraction step 1)
- Check: with fewer than three, it keeps them apart; with three or more, it records what is stable and what varies and whether to extract; and names who decided it. (earned-abstraction steps 2, 3)
- Check: it adds no mode or flag parameter to an existing piece to cover a new case. (earned-abstraction, violation "Mode flags revealing a premature abstraction")

## intentionally-public

Item: "what does the package expose to outside callers?" (intentionally-public steps 2, 5)

- Check: the design lists what the change makes public, each with the outside caller that needs it now, and names who decided it. (intentionally-public step 2)
- Check: it records that the public surface reads as what the package does, not a list of what callers happened to need, and names who decided it. (intentionally-public step 5)

## be-your-name

Item: "does each new public name say everything its code does?" (be-your-name, violation "Overloaded names hiding multiple responsibilities")

- Check: each package, type and operation the design names says everything it does, with no name covering several jobs and no abbreviation in a public name; who decided the names is named.

## compliance-test-suites

Item: "does an interface have two or more implementations that must behave the same?" (compliance-test-suites step 1)

- Check: the design names each interface with two or more implementations (stateful test doubles included), or states there is none, and names who decided it. (compliance-test-suites step 1)
- Check: for each, it records that one shared suite proves every implementation, and names who decided it. (compliance-test-suites steps 2, 5)

## testing__contract

Item: "for each outside party, does the system consume its service, provide one to it, or both?" (testing__contract step 1)

- Check: for each outside party the design names, it records the direction and names who decided it. (testing__contract step 1)
- Check: for each consumed service, it records that tests cover only what the system uses, against a stand-in, and names who decided it. (testing__contract step 2)
- Check: for each provided service whose consumers the team does not control, it records how the consumers' expectations are checked before a change, and names who decided it. (testing__contract step 3)

## testing (layer selection)

Item: "which test layers does the feature use, and what does each prove?" (testing steps 3, 4)

- Check: the design records which layers are used (unit, black-box, contract, end-to-end) and what each one proves, and names who decided it. (testing step 3)
- Check: it pushes each rule to the cheapest layer that catches it, keeping black-box tests to one happy and one unhappy path per boundary, and names who decided it. (testing steps 2, 4)

## testing__black-box-integration

Item: "what does a black-box test enter through, what does it stub, and which paths does it take?" (testing__black-box-integration steps 1, 2, 5)

- Check: the design names the public interface black-box tests drive, and names who decided it. (step 1)
- Check: it records what runs for real (the service's own store and workers) and what is stubbed (everything across the service boundary), and names who decided it. (step 2)
- Check: it names one happy and one unhappy path per feature boundary, the unhappy one the most important failure a consumer would hit, ranked by what it costs, and names who decided it. (testing__black-box-integration step 5)

## time-in-tests

Item: "how does each test that depends on time get its times?" (time-in-tests step 1)

- Check: for each behaviour the design says depends on the time, it records which case of step 1 applies (a decision given the time, data of an age, time passing) and how the test gets its time, and names who decided it. (time-in-tests step 1)
- Check: it records that the clock is read once per piece of work, in coordination, and passed in, and names who decided it. (time-in-tests step 2)
- Check: where a test lets time pass, it records that the clock enters as a collaborator, never as a setting the shipped program reads, and names who decided it. (time-in-tests step 4)

## dont-fly-blind

Item: "what signal shows the change is not working once it is live?" (dont-fly-blind)

- Check: the design names the signals that show the change failing in production, scaled to its risk, and names who decided it.
- Check: each signal measures health (errors, delays, items stuck), not only activity, and the design names who decided it. (dont-fly-blind, violation "Vanity metrics")

## practicality-beats-purity

Item: "where the design breaks a rule on purpose, is that written down and agreed?" (practicality-beats-purity)

- Check: for each rule the design breaks on purpose, it names the rule, what following it would cost, what breaking it gains, and who other than its author agreed; or it states it breaks none.

## say-it-once

Item: "where is the feature's reasoning kept?" (say-it-once step 2)

- Check: the design keeps the feature's reasoning (why it is built this way) once, in the design itself, and names who decided it. (say-it-once step 2)
