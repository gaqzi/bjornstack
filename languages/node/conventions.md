Unreviewed: copied as-is from workflow:test-design at 6614cf315bd6ced0b3b9509d13947380512b2cd2; not yet checked against bjornstack's tenets and strategies.
# Node conventions

How the concepts in `SKILL.md` are spelled in JavaScript and TypeScript.
Read this before writing or reviewing a Node or browser test. Deeper
references:

- `browser-spec.md`: a complete Playwright spec showing factories,
  observer, driver, and scenarios. Read when writing a browser test.

Test files match `*.test.{js,ts}` for `node --test` and `*.spec.{js,ts}`
for Playwright.

## Mapping

| Concept | Node |
|---|---|
| Overrides factory | `const mixer = (overrides = {}) => ({ ...CLEAN, ...overrides })` |
| Fluent builder | class with `with*` methods and `build()`, exported from one `a` module |
| Scenario | `const greenTea = (overrides = {}) => mixer({ target: 70, ...overrides })` |
| Whole-state comparison | `assert.deepEqual` (`node:assert/strict`) or `expect(x).toEqual(y)` |
| Retrying comparison | `await expect.poll(() => observe(page)).toEqual(want)` |
| Table | array of cases, `for (const c of cases) describe(...)` |
| Mock | hand-written object or function returning configured values |
| Observer / driver | `readMixer(page)` and `setMixer(page, mixer)` in a browser spec |

## Rules

1. **Solitary tests use `node --test` and `node:assert/strict`.** No test
   framework is needed for pure functions; `deepEqual` is the whole-state
   comparison. The call is the driver and the return value the observer,
   so only factories remain:

   ```js
   function brew(overrides = {}) {
     return { totalMl: 500, targetC: 75, roomC: 15, ...overrides };
   }
   function mix(overrides = {}) {
     return { boilingMl: 353, coldMl: 147, warning: null, ...overrides };
   }

   it("needs no boiling water when the target equals room temperature", () => {
     assert.deepEqual(
       mixWater(brew({ targetC: 15 })),
       mix({ boilingMl: 0, coldMl: 500, warning: "below-room" }),
     );
   });
   ```
2. **Browser specs use `expect.poll` for the comparison** so it keeps the
   auto-retry per-element matchers have. One `poll` per test, or per
   named step.
3. **The observer is one `page.evaluate`** returning the whole state in
   the factory's shape, with floats rounded inside it.
4. **The driver goes through the UI**, never through `page.evaluate` that
   sets internal state, so it exercises the same path a user does.
5. **Seeding is a driver too.** Opening the page with URL params or
   storage pre-filled is a function taking the relevant factory's output
   (`openMixer(page, { stored: settings({ temp: 80 }) })`).
6. **`describe` and `it` or `test` names are sentences.** The describe
   gives the situation, the test the outcome.
7. **Mocks are plain objects.** A collaborator mock is an object whose
   methods return the values the test configured and throw on anything
   unconfigured. No auto-mocking that returns `undefined` by default.
8. **TypeScript**: type the factory's return so an override with a typo
   fails to compile. `Partial<Mixer>` for the overrides parameter.
