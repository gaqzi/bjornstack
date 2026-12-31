"""A task bead as `bd export` writes it."""

import copy

CLEAN = {
    "_type": "issue",
    "id": "rb-b1",
    "title": "Export one order",
    "description": "Write one order as JSON.",
    "status": "open",
    "priority": 2,
    "issue_type": "task",
    "owner": "owner@example.com",
    "created_at": "2026-11-01T09:00:00Z",
    "created_by": "Author",
    "updated_at": "2026-11-01T09:00:00Z",
    "labels": ["area:api"],
    "dependency_count": 0,
    "dependent_count": 0,
    "comment_count": 0,
}


def dependency(issue_id, depends_on_id, type):
    return {
        "issue_id": issue_id,
        "depends_on_id": depends_on_id,
        "type": type,
        "created_at": "2026-11-01T09:06:00Z",
        "created_by": "Author",
        "metadata": "{}",
    }


class BeadBuilder:
    def __init__(self):
        self._record = copy.deepcopy(CLEAN)
        self._dependencies = []

    def _set(self, field, value):
        self._record[field] = value
        return self

    def _set_text(self, field, text):
        # bd export omits an empty text field and a bead with no labels.
        if text == "":
            self._record.pop(field, None)
            return self
        return self._set(field, text)

    def with_id(self, id):
        return self._set("id", id)

    def with_title(self, title):
        return self._set("title", title)

    def with_description(self, description):
        return self._set_text("description", description)

    def with_design(self, design):
        return self._set_text("design", design)

    def with_acceptance_criteria(self, acceptance_criteria):
        return self._set_text("acceptance_criteria", acceptance_criteria)

    def with_notes(self, notes):
        return self._set_text("notes", notes)

    def with_status(self, status):
        return self._set("status", status)

    def with_labels(self, *labels):
        if not labels:
            self._record.pop("labels", None)
            return self
        return self._set("labels", list(labels))

    def with_issue_type(self, issue_type):
        return self._set("issue_type", issue_type)

    def epic(self):
        return self.with_issue_type("epic")

    def with_dependent_count(self, count):
        return self._set("dependent_count", count)

    def with_parent(self, epic_id):
        self._dependencies.append((epic_id, "parent-child"))
        return self

    def with_dependency(self, target_id, type):
        self._dependencies.append((target_id, type))
        return self

    def blocked_by(self, blocker_id):
        return self.with_dependency(blocker_id, "blocks")

    def closed_as(self, reason):
        self._record["closed_at"] = "2026-11-01T09:30:00Z"
        self._record["close_reason"] = reason
        return self._set("status", "closed")

    def build(self):
        record = copy.deepcopy(self._record)
        if self._dependencies:
            record["dependencies"] = [
                dependency(record["id"], target, type)
                for target, type in self._dependencies
            ]
            # bd counts only the blockers, not the parent
            record["dependency_count"] = sum(
                1 for _, type in self._dependencies if type == "blocks"
            )
        return record


def bead():
    return BeadBuilder()
