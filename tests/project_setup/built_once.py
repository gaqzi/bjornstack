"""A directory that is expensive to make, built once and then only copied."""

import fcntl
import shutil


def built_once(shared, name, build):
    """`shared / name` as `build(directory)` left it, built by the first caller.

    The xdist workers share `shared`, so a lock holds the others back while
    one builds. It is built where it stays, so a path to it that a later
    build writes into its own files holds. Callers never write to it.
    """
    directory = shared / name
    built = shared / f"{name}.built"
    with open(shared / f"{name}.lock", "w") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        if not built.exists():
            shutil.rmtree(directory, ignore_errors=True)
            directory.mkdir()
            build(directory)
            built.touch()
    return directory
