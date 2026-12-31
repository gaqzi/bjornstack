"""The .beads/config.yaml bd init leaves, with the keys the install plans."""


def beads_config(prefix="wf", shared_server=True, auto_commit=None):
    """The config text; a key given as None is absent."""
    lines = [f'issue-prefix: "{prefix}"'] if prefix else []
    nested = []
    if shared_server is not None:
        nested.append(f"    shared-server: {str(shared_server).lower()}")
    if auto_commit is not None:
        nested.append(f'    auto-commit: "{auto_commit}"')
    return "\n".join([*lines, "dolt:", *nested]) + "\n"
