"""Reading a JUnit XML report from its bytes."""

import math
import re
from dataclasses import dataclass
from decimal import Decimal, InvalidOperation
from xml.etree import ElementTree

from bs_checks.suites.errors import error_text

# The control characters XML does not allow.
_CONTROLS = re.compile(rb"[\x00-\x08\x0b\x0c\x0e-\x1f]")
# Where a control character is kept while its report is parsed, in Unicode's
# private use area.
_KEPT = 0xE000


@dataclass(frozen=True)
class Case:
    """One test of a report.

    error is None unless the test failed, and empty when the report says
    nothing about why. file is its file attribute, empty without one. seconds
    is how long it took, None when the report gives no number.
    """

    class_name: str
    name: str
    error: str | None
    skipped: bool
    flaky: bool
    file: str
    seconds: Decimal | None


def read_report(content):
    """Return the Cases of the report in content, in its order.

    Returns None when content cannot be read: it is not XML, or not JUnit's.
    """
    try:
        root = _parse(content)
    except (ElementTree.ParseError, LookupError, ValueError):
        return None
    if root.tag not in ("testsuites", "testsuite"):
        return None
    return tuple(_case(element) for element in root.iter("testcase"))


def _parse(content):
    """Return the root element of content.

    Control characters that XML does not allow are read as they are, because
    node writes them so. Raises as ElementTree.fromstring does.
    """
    try:
        return ElementTree.fromstring(content)
    except ElementTree.ParseError:
        kept, count = _CONTROLS.subn(
            lambda found: chr(_KEPT + found[0][0]).encode(), content
        )
        if not count:
            raise
    root = ElementTree.fromstring(kept)
    restored = {_KEPT + number: number for number in range(32)}
    for element in root.iter():
        if element.text is not None:
            element.text = element.text.translate(restored)
        for name, value in element.attrib.items():
            element.set(name, value.translate(restored))
    return root


def _case(element):
    failures = [child for child in element if child.tag in ("failure", "error")]
    error = None
    if failures:
        error = error_text(
            [
                (failure.get("message", ""), failure.text or "")
                for failure in failures
            ]
        )
    return Case(
        class_name=element.get("classname", ""),
        name=element.get("name", ""),
        error=error,
        skipped=element.find("skipped") is not None,
        flaky=any(
            child.tag in ("flakyFailure", "flakyError") for child in element
        ),
        file=element.get("file", ""),
        seconds=_seconds(element.get("time", "")),
    )


def _seconds(text):
    """Return the number in text, or None when it holds no finite one."""
    try:
        # float also refuses what is too large to be written out as a time.
        finite = math.isfinite(float(text))
        # Decimal refuses an exponent too long for it, which float reads as 0.
        return Decimal(text) if finite else None
    except (ValueError, InvalidOperation):
        return None
