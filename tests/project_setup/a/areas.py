"""The areas file as it is written in a project: one record per area key."""

import copy
import json


def areas_file(*keys):
    return (
        json.dumps(
            {
                "areas": {
                    key: {"loads": ["repo"], "rules": [], "dirs": [f"{key}/"]}
                    for key in keys
                }
            }
        )
        + "\n"
    )


class AreasBuilder:
    def __init__(self):
        self._areas = {}

    def with_area(self, key, **fields):
        # a field is written as given, so a test can put any JSON value in loads or rules
        self._areas[key] = {"loads": [], "rules": [], "dirs": [f"{key}/"], **fields}
        return self

    def layered(self):
        """core on its own; api loads core and has the rules testing and style; web on its own; top loads api."""
        return (
            self.with_area("core")
            .with_area("api", loads=["core"], rules=["testing", "style"])
            .with_area("web")
            .with_area("top", loads=["api"])
        )

    def build(self):
        """The areas object as parsed: area key to its record."""
        return copy.deepcopy(self._areas)

    def text(self):
        return json.dumps({"areas": self._areas}) + "\n"


def areas():
    return AreasBuilder()
