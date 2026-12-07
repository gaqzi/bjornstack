Unreviewed: copied as-is from workflow:test-design at 6614cf315bd6ced0b3b9509d13947380512b2cd2; not yet checked against bjornstack's tenets and strategies.
# Python conventions

How the concepts in `SKILL.md` are spelled in Python. Read this before
writing or reviewing a Python test.

pytest is the expected runner and style: plain `assert`, functions rather
than `unittest.TestCase` classes, `parametrize` for tables. Use it unless
the project has already committed to something else.

Test files match `test_*.py` and `*_test.py`.

## Mapping

| Concept | Python |
|---|---|
| Overrides factory | `def mixer(**overrides) -> Mixer: return replace(CLEAN, **overrides)` |
| Inputs of a function | `def order(**overrides): return {**CLEAN_ORDER, **overrides}` then `quote(**order(member=True))` |
| Fluent builder | class with `with_*` methods and `build()`, in a `tests/a/` package |
| Scenario | `def green_tea(**overrides): return mixer(target=70, **overrides)` |
| Whole-state comparison | `assert got == want` on a frozen dataclass or dict |
| Table | `@pytest.mark.parametrize` over `pytest.param(..., id="sentence")` |
| Mock | hand-written fake or `unittest.mock` with `spec_set` and no default returns |
| Retrying comparison | framework wait, or a small `until(lambda: observe(page) == want)` |
| Observer / driver | functions in the test module, named for what they read or apply |

## Rules

1. **State is a frozen dataclass.** `dataclasses.replace` is the overrides
   mechanism, `==` is the whole-state comparison, and pytest's assertion
   rewriting shows the diff. A dict works for small states; a dataclass
   catches an override with a typo.
2. **Nested groups are nested dataclasses** with their own factory, so an
   override calls the child factory: `mixer(sliders=sliders(target=70))`.
3. **Parametrize ids are sentences.** Use `pytest.param(inputs, want,
   id="...")` per row so the name sits next to the case and failures read
   as behaviour, not `[case2]`.
4. **Mocks have no defaults.** With `unittest.mock`, construct with
   `spec_set=` and configure every return value in the test. A `Mock()`
   that returns a `Mock` for any attribute is exactly the sensible-default
   leak `SKILL.md` forbids. A hand-written fake class is often clearer.
5. **No fixtures for state.** Pytest fixtures are for resources (a
   database connection, a temp dir, a browser). The state a test compares
   comes from factories, so the test shows what differs. A fixture named
   after a noun that returns a default object hides the default.
6. **Test names are sentences** in `snake_case`:
   `test_needs_no_boiling_water_when_target_equals_room`.
7. **Builders in `tests/a/`** as a package, one module per noun, re-exported
   from `tests/a/__init__.py` so `from tests import a` lists them all.
8. **Round floats in the observer**, or compare with `pytest.approx` on
   the one field that needs it, never on the whole state.
