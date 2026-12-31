"""Solitary unit test of the claim half of script/context.

claim_command is the argv of the one write, with the id after `--` so an
id can never be read as a flag. Reading the arguments is tested in
test_context_call_unit.py.
"""

from project_setup.scripts import load_script

context = load_script("context")


def test_the_claim_command_updates_the_bead_with_the_id_after_the_option_terminator():
    assert context.claim_command("rb-1") == ["bd", "update", "--claim", "--", "rb-1"]
