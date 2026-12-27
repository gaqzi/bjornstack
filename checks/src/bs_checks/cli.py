"""The bs-fmt command."""

import sys


def main(argv=None, version="unknown") -> int:
    """Print the version for a lone `--version` and return the exit status.

    argv is the arguments after the command's name, sys.argv's when None.
    Any other arguments, or none, print the usage line on stderr and
    return 2.
    """
    args = sys.argv[1:] if argv is None else argv
    if args != ["--version"]:
        print("usage: bs-fmt --version", file=sys.stderr)
        return 2
    print(f"bs-fmt {version}")
    return 0
