"""A repo's script/local/decisions.py: what the repo owns to extend script/decisions."""

COMMENT_ONLY = "# This repo changes nothing in script/decisions yet.\n"


class LocalDecisionsBuilder:
    def __init__(self):
        self._out = None
        self._printed = []
        self._returned = None
        self._has_hook = False

    def with_out(self, path):
        self._out = path
        return self

    def with_hook_printing(self, expression):
        """The hook prints this Python expression (source text) when it runs."""
        self._has_hook = True
        self._printed.append(expression)
        return self

    def with_hook_returning(self, value):
        self._has_hook = True
        self._returned = value
        return self

    def build(self):
        lines = [COMMENT_ONLY]
        if any("os." in expression for expression in self._printed):
            lines.append("import os\n")
        if self._out is not None:
            lines.append(f"DECISIONS_OUT = {self._out!r}\n")
        if self._has_hook:
            lines.append("def decisions_after(path):\n")
            lines += [f"    print({expression})\n" for expression in self._printed]
            lines.append(f"    return {self._returned!r}\n")
        return "".join(lines)

    def write(self, root):
        local = root / "script" / "local"
        local.mkdir(parents=True, exist_ok=True)
        (local / "decisions.py").write_text(self.build())
        return root


def local_decisions():
    return LocalDecisionsBuilder()
