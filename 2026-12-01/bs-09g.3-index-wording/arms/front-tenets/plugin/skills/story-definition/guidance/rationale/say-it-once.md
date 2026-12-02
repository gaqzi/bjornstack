# Say It Once: rationale

<!-- Rationale below — read when creating protocols, reviewing, or
questioning the strategy. Not needed for routine application. -->

## Rationale

### The rewrite test

Step 1 sorts reasoning by asking whether it would survive a rewrite with
the same behaviour. "Typing must not lag on a 500 KB file" survives any
rewrite: it is why the feature is built the way it is, and it belongs to
the feature. "A gap buffer, not a rope" or "grow by doubling" would change
with the code: they are how this implementation meets the requirement, so
they live beside it.

The only thing said twice is a requirement or rule restated in one
sentence where the code relies on it. That repeat is deliberate: it sits
where a change would break it, so it is read every time the code is
changed, and a test can catch it going false. The reasoning behind it
lives in one place.

### Example

Before — a text buffer, with a design document that also covers it:

```
docs/design/editor.md
  Typing must not lag on files of a few hundred kilobytes.
  We use a gap buffer: text with a run of free slots at the edit point.
  We rejected a rope: more memory, more code, no gain for local edits.
  The gap grows by doubling, at least 64 slots.
  One loop owns every open document, so buffers take no locks.

// Buffer stores one document's text. See docs/design/editor.md for
// the design.
type Buffer
  data, gapStart, gapEnd, cursor

// Why 64: docs/design/editor.md, "Gap growth".
const minGap = 64
```

After:

```
docs/design/editor.md
  Typing must not lag on files of a few hundred kilobytes.
  One loop owns every open document; nothing else touches one directly.

// Buffer stores one document's text. Typing at the cursor costs the
// same however large the document is.
//
// A Buffer belongs to the editor loop and takes no locks; two callers
// at once corrupt the text.
type Buffer
  // A gap buffer: free slots sit at the last edit, so typing writes
  // into them without moving the rest. A rope would also be fast, but
  // costs more memory and code for no gain when people edit in one
  // place at a time.
  //
  //   buf: [ h e l l o _ _ _ _ w o r l d ]
  //                    ^gs     ^ge
  //
  // gs is the first free slot, ge the first character after the gap.
  // The text is buf before gs followed by buf from ge. Every edit
  // first moves the gap so gs is at the cursor.
  buf, gs, ge, cursor

// Doubling keeps inserts cheap; 64 stops small files regrowing every
// few keystrokes.
const minGap = 64
```

- The requirement and the ownership of documents survive a rewrite → the
  design document (step 2).
- Gap buffer over rope, the growth rule, the picture → the code; they
  change if the implementation does (steps 3.2 and 3.3).
- `gs` and `ge` are short because the overview inside the type defines
  them and only the type's methods use them. It sits inside the type,
  where people changing the code read it, not in what callers read
  (step 3.3).
- "Takes no locks" is a rule callers must follow that the code can't
  enforce → kept in the type's documentation, where callers read it, with
  what breaks (step 4.2). The design document says one loop owns
  documents; the type says what that means for a caller.

### Why not fewer comments

Shorter code is not the goal. The comments that matter most are rules the
code relies on, and a reader will trust them. That makes an unenforced
rule the most dangerous comment in a file: it reads like a guarantee. So
the strategy keeps those comments and asks for each one whether the code
can make it true instead.

### Cross-references

- **Scrub on Entry** (FEAL): a domain object built from validated input
  is the usual way to make "this value is already normalised" true in
  code instead of in a comment (step 4.1).
- **Tidy or Change**: moving reasoning between comments, documents and
  commits is tidying; enforcing a rule (step 4.1) changes behaviour and
  goes in its own change.
- **Earned Abstraction**: an annotation naming a pattern from the pattern
  vocabulary is a one-sentence how at the point of use (step 3.2) — it
  stays. The vocabulary holds the pattern family; why this implementation
  took its variant stays in the code.
