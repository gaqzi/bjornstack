"""The git origins shared by the fake bd test and the real bd contract test.

Both files run these cases: test_fake_bd_dolt_remote_add.py against
shims.FAKE_BD, contract/test_dolt_remote_read.py against the real bd.
Each refused row is (id, origin, derived dolt remote url); {bare} in a
local origin is the path of a bare repo.
"""

REFUSED_ORIGINS = [
    (
        "https",
        "https://example.invalid/me/shop.git",
        "git+https://example.invalid/me/shop.git",
    ),
    (
        "http",
        "http://example.invalid/me/shop.git",
        "git+http://example.invalid/me/shop.git",
    ),
    (
        "ssh",
        "ssh://git@example.invalid/me/shop.git",
        "git+ssh://git@example.invalid/me/shop.git",
    ),
    (
        "scp-like",
        "git@example.invalid:me/shop.git",
        "git+ssh://git@example.invalid/me/shop.git",
    ),
]
LOCAL_ORIGINS = [("local path", "{bare}"), ("file url", "file://{bare}")]
