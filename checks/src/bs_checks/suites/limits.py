"""The time limits of .bjornstack/test-limits.toml, and what is over them."""

import tomllib
from dataclasses import dataclass
from decimal import ROUND_HALF_UP, Decimal, InvalidOperation

_KEYS = ("warn", "fail")


@dataclass(frozen=True)
class Limits:
    """The seconds a suite may take before it is said, and before it fails."""

    warn: Decimal
    fail: Decimal


@dataclass(frozen=True)
class Overrun:
    """A suite's time above one of its limits.

    limit is the highest one passed. fails says that this fails the suite, and
    excused that only a busy machine keeps it from doing so. load is the
    1-minute load as shown, None when it could not be read.
    """

    limit: Decimal
    fails: bool
    excused: bool
    load: Decimal | None
    cores: int


def parse_limits(content):
    """Return the limits in content, the bytes of the file, and its mistakes.

    The limits are {suite: Limits}, for each suite that has both. Each mistake
    is worded to follow the file's name in an error message, and with any of
    them there are no limits.
    """
    try:
        document = tomllib.loads(content.decode(), parse_float=Decimal)
    except UnicodeDecodeError:
        return {}, ["is not UTF-8."]
    except tomllib.TOMLDecodeError as error:
        said = f"{error.msg} at line {error.lineno}, column {error.colno}"
        return {}, [f"is not TOML: {said}."]
    # What tomllib lets through from a number too large to read or from arrays
    # nested too deep. It must follow the two above, which are ValueErrors too.
    except (InvalidOperation, ValueError, RecursionError):
        return {}, ["holds a value that cannot be read."]
    mistakes = [
        mistake
        for suite, table in document.items()
        for mistake in _table_mistakes(suite, table)
    ]
    if mistakes:
        return {}, mistakes
    limits = {
        suite: Limits(Decimal(table["warn"]), Decimal(table["fail"]))
        for suite, table in document.items()
        if all(key in table for key in _KEYS)
    }
    return limits, []


def _table_mistakes(suite, table):
    if not isinstance(table, dict):
        return [f'has a "{suite}" that is not a table.']
    mistakes = [
        f'has the unknown key "{key}" for "{suite}".'
        for key in table
        if key not in _KEYS
    ]
    wrong = [
        key for key in _KEYS if key in table and not _above_zero(table[key])
    ]
    mistakes += [
        f'has a {key} for "{suite}" that is not a number above 0.'
        for key in wrong
    ]
    both = all(key in table for key in _KEYS)
    if both and not wrong and table["warn"] > table["fail"]:
        mistakes.append(f'has a warn for "{suite}" that is above its fail.')
    return mistakes


def _above_zero(value):
    # type, not isinstance: true and false are ints to isinstance.
    if type(value) is int:
        return value > 0
    return type(value) is Decimal and not value.is_nan() and value > 0


def shown_load(load):
    """Return the load to 0.1, a half upwards, or None when load is None."""
    if load is None:
        return None
    # str gives the decimal number the float stands for, such as 15.95.
    return Decimal(str(load)).quantize(Decimal("0.1"), ROUND_HALF_UP)


def overrun(seconds, limits, load, cores, passed):
    """Return the Overrun of a suite that took seconds, or None.

    seconds is the time as shown and load the shown_load read as the suite
    started. limits is None for a suite without them. passed says whether the
    suite would be ok without its limits.
    """
    if limits is None or seconds <= limits.warn:
        return None
    if seconds <= limits.fail:
        return Overrun(limits.warn, False, False, load, cores)
    excused = passed and load is not None and load >= cores
    return Overrun(limits.fail, not excused, excused, load, cores)
