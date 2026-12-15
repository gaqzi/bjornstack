# test-sections: no Arrange/Act/Assert comments in tests

Catalog build-order entry 13 (`docs/guards/go-catalog.md`, list b,
b-test-sections): a grep-style CI check over `_test.go` files.

## Rule enforced

`languages/go.md` test-body-sections, under "Unit tests and
coordinators": a test body runs setup, action and assertion with a
blank line between each, and no comment names a section (`// Arrange`,
`// Act`, `// Assert`, `// Given`, `// When`, `// Then`).

Files:

- `check.sh`: POSIX sh; `find` plus `grep -E -i` over every
  `*_test.go` under the directories given (default `.`). Exits 1 and
  prints `file:line: text` for each flagged line, 2 on a missing
  directory.
- `bad/`: Arrange/Act/Assert comments, a `Given:` comment with text,
  and a joined `When/Then`. Each test carries a comment naming the rule.
- `good/`: the same tests with blank lines only, plus a prose comment
  starting with "When" that the check leaves alone.

## Protocol handoff

- **Rule ids:**
  - b-test-sections: `languages/go.md` test-body-sections § Pattern
    mappings > Unit tests and coordinators.
- **Guard covers:**
  - b-test-sections: a `//` comment in a `_test.go` file that is a
    section word alone, a section word and a colon, or section words
    joined by `&`, `/`, `,`, `+` or `and`.
- **Protocol keeps:**
  - b-test-sections: a section word followed by prose (`// Given a
    user`), a trailing period (`// Act.`), block comments, and helpers
    outside `_test.go` files (`test/a`).

## Command

Run from this directory:

```sh
sh check.sh bad
sh check.sh good
```

In CI: `sh examples/guards/test-sections/check.sh .` from the module
root, or copy the script to `script/`.

## Output on bad/

```
bad/total_test.go:13:	// Arrange  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:16:	// Act  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:19:	// Assert  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:26:	// Given: no prices  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
bad/total_test.go:29:	// When/Then  <- b-test-sections: no section comments in tests (languages/go.md test-body-sections)
exit=1
```

## Output on good/

```
exit=0
```

## False positives and negatives

The pattern flags a `//` comment that is a section word alone, a
section word followed by a colon and anything (`// Given: a user`), or
section words joined by `&`, `/`, `,`, `+` or `and` (`// Arrange & Act`,
`// When/Then`). Case and leading whitespace do not matter, nor does a
missing space after `//`. Checked on a scratch file:

- Flagged: `// arrange & act`, `// Then:`, `//Assert`.
- Not flagged (false negatives): `// Act.` (trailing period),
  `/* Arrange */` (block comment), `// Given a user` (a section word
  followed by prose with no colon). The last is deliberate: the
  catalog's suggested pattern `^\s*//\s*(arrange|...|then)\b` also
  matches prose such as `// When the cache misses, Load reads the file.`,
  a legitimate comment, and that false positive would be common in
  test files. Telling `// Given a user` from `// When the cache misses`
  needs judgment, so the check takes the narrower pattern.
- Not scanned: non-test `.go` files, and test helpers in `test/a` or
  other non-`_test.go` files.
- False positive: a line inside a raw string literal in a test that
  looks like `// Act` is flagged; grep does not know Go syntax. An
  analyzer walking `ast.File.Comments` would not have this, at the
  cost of a build step.

## Tried / didn't work

- The catalog's pattern as written (`\b` after the word): it flags any
  comment that starts with "When", "Then" or "Given" as prose; dropped
  for the narrower pattern above.
- `grep -P` for `\s` and `\b`: not POSIX and missing from BSD grep;
  the script uses `[[:space:]]` with `-E`, and runs under dash as well
  as bash.
