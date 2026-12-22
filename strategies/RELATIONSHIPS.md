# Strategy Relationships

How strategies connect to each other and where they sit in the design
landscape. This is a derived view — the cross-references in each strategy
file are authoritative. This document provides the overview.

## Relationship graph

Composition chains and cross-family bridges. Dotted lines are meta-strategy
dispatch; solid lines are composition or mutual reference. Not every
cross-reference appears — individual files are authoritative.

```mermaid
graph TD
    subgraph testing [Testing]
        TLS["Test Layer Selection"] -.->|dispatches| UT["Unit Testing"]
        TLS -.->|dispatches| BBIB["Black Box Integration"]
        TLS -.->|dispatches| CT["Contract Testing"]
        OILD["Outside-In Loop"] --> UT
        OILD --> BBIB
        ITE["Isolated Test Execution"] -->|downstream| TDB["Test Data Builders"]
        TDB -->|downstream| WOA["Whole-Object Assertion"]
        TDB -->|downstream| PTS["Parameterized Test Structure"]
        TDB -->|downstream| CTS["Compliance Test Suites"]
        PTS <--> WOA
        PTS <--> ITE
        PAST["Public API Surface Testing"] <--> BBIB
        TIT["Time in Tests"]
        RBE["Review by Experiment"]
    end

    subgraph structure [Structure]
        DFP["Domain-First Packaging"] <--> BC["Boundary Communication"]
        IP["Intentionally Public"]
        SOE["Scrub on Entry"]
        SIO["Say It Once"]
        FI["Failure Identity"]
        UTC["UTC Computation"]
    end

    subgraph evolution [Evolution]
        GDB["Grow Don't Break"] <--> FYC["Flag Your Changes"]
        ToC["Tidy or Change"] <--> FYC
        EA["Earned Abstraction"]
        ROF["Recorded Old Forms"]
        PaF["Prune and Fold"]
        TVS["Thin Vertical Slice"] --> ToC
        TVS --> FYC
    end

    BC <--> GDB
    IP <--> GDB
    IP <--> PAST
    BC --> CT
    DFP <--> TDB
    DFP <--> SOE
    SIO --> SOE
    SIO --> ToC
    SIO --> EA
    PaF <--> TLS
    PaF <--> EA
    BC <--> FI
    SOE --> FI
    SOE <--> UTC
    UTC <--> TDB
    UT <--> DFP
    TIT <--> UTC
    TIT <--> TDB
    TIT --> UT
```

## Strategy families

Strategies cluster into three families. Placement is approximate — the
cross-references are authoritative, not this diagram.

```
    STRUCTURE              TESTING                  EVOLUTION
┌────────────────┰──────────────────────────┰──────────────────┐
│                ┃                          ┃                  │
│  DFP  ·  IP    ┃  TLS  ·  UT  ·  BBIB     ┃  GDB  ·  FYC     │
│                ┃  OILD  ·  CT             ┃  ToC  ·  ROF     │
│                ┃                          ┃  TVS  ·  PaF     │
│  SOE  ·  SIO   ┃  ITE  ·  TDB  ·  PAST    ┃                  │
│  FI  ·  UTC    ┃  PTS  ·  WOA  ·  CTS     ┃                  │
│                ┃  TIT  ·  RBE             ┃                  │
│           BC ··╂··························╂·· EA             │
│                ┃                          ┃                  │
└────────────────┸──────────────────────────┸──────────────────┘
```

**Structure** — how code is organized: domains, boundaries, visibility,
validation, which time zone computations use, how failures are told
apart, and where its reasoning is written down.

**Testing** — how code is verified: test layer selection, case structure,
data builders, assertions, how a test gets its times, how a reviewer
tries a finished change.

**Evolution** — how code changes safely: separating cleanup from behavior,
progressive rollout, earned abstraction, which old forms the code
keeps until it moves as a whole, how a feature is sliced so a
useful part lands first, and how a set's parts are pruned and folded.

Two strategies straddle families:
- **BC** defines boundary contracts (structure) but is heavily referenced by
  evolution strategies (GDB, FYC) because contracts must evolve safely.
- **EA** governs when to abstract (evolution) but testing strategies (UT,
  TDB) use it as a decision criterion for test helper extraction.

## Common entry points

Context determines which strategy is primary. These are common starting
points per family:

**Structure work** (where do things live, how do they communicate):
- Start with **DFP** — organize code by domain.
- **IP** follows — decide what's public.
- **BC** follows — define how boundaries talk.
- **SOE** refines — validate at the boundaries DFP establishes.

**Testing work** (what to test, how to test it):
- Start with **TLS** — classify what you're verifying to pick the right layer.
- **OILD** sequences the work — coordinator first, then computation, then integration.
- **UT**, **BBIB**, or **CT** follow from the classification.
- **ITE** + **TDB** for test infrastructure; **PTS** + **WOA** for test structure.
- **TIT** when a test depends on the time — data first, a controlled clock only when time passing is the subject.

**Evolution work** (how to ship change safely):
- Start with **ToC** — separate tidying from behavior change.
- **FYC** for progressive rollout of new behavior.
- **GDB** for backward-compatible boundary evolution.
- **EA** as a check — is abstraction earned or premature?
- **ROF** when a better form arrives — record the old form the code
  keeps, and raise the migration in the periodic review.
- **TVS** when a feature starts — decide whether it needs a slice 0
  of groundwork, and what slice 1 delivers.
- **PaF** before adding a test, rule or step, when work closes, or
  when a third case is about to be added — check what the set already
  gives, prune and fold.
