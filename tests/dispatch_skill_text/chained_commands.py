import re

COMMAND_WORDS = {"git", "bash", "sh", "echo", "cd", "read", "nix"}
SKILL_SCRIPT_PREFIX = "<this skill's dir>/script/"
ASSIGNMENT = re.compile(r"[A-Za-z_][A-Za-z0-9_]*=")
PLACEHOLDER = re.compile(r"<[^<>]*>")
QUOTED = re.compile(r"'[^']*'")
INLINE_SPAN = re.compile(r"`([^`\n]+(?:\n[^`\n]+)*)`")
# Tried left to right; `>>` is listed before `>` so it wins at the same place.
CHAIN_TOKEN = re.compile(r"&&|>>|(?<!\S)>|(?<!\S)cd(?=\s+\S)|;|\|")
QUOTE_SAFE_TOKENS = {";", "|"}


def chained_commands(text):
    """Return one failure line per command span in text that holds a chain."""
    failures = []
    for line_number, span in command_spans(text):
        token = chain_token(span)
        if token:
            failures.append(f"SKILL.md:{line_number}: {token} in `{span}`")
    return failures


def command_spans(text):
    """Yield (line, span) for each inline span and fenced line, in line order."""
    lines = text.split("\n")
    spans = []
    outside_fences = []
    in_fence = False
    for number, line in enumerate(lines, start=1):
        if line.lstrip().startswith("```"):
            in_fence = not in_fence
            outside_fences.append("")
        elif in_fence:
            spans.append((number, line.strip()))
            outside_fences.append("")
        else:
            outside_fences.append(line)
    prose = "\n".join(outside_fences)
    for match in INLINE_SPAN.finditer(prose):
        number = prose.count("\n", 0, match.start()) + 1
        spans.append((number, " ".join(match.group(1).split("\n"))))
    spans.sort(key=lambda item: item[0])
    return [(number, span) for number, span in spans if is_command_span(span)]


def is_command_span(span):
    if span.startswith(SKILL_SCRIPT_PREFIX):
        return True
    first_word = span.split(None, 1)[0] if span.strip() else ""
    if first_word.startswith("/") and "/script/" in first_word:
        return True
    return first_word in COMMAND_WORDS or bool(ASSIGNMENT.match(first_word))


def chain_token(span):
    blanked = PLACEHOLDER.sub(lambda m: "_" * len(m.group()), span)
    quoted = QUOTED.sub(lambda m: "_" * len(m.group()), blanked)
    for match in CHAIN_TOKEN.finditer(blanked):
        token = match.group()
        if token in QUOTE_SAFE_TOKENS and quoted[match.start()] != token:
            continue
        return token
    return None
