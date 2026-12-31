"""A decision bead as `bd export` writes it."""

import copy
import json

CLEAN = {
    "_type": "issue",
    "id": "rb-d1",
    "title": "Use a queue",
    "description": "d",
    "status": "open",
    "priority": 2,
    "issue_type": "decision",
    "owner": "owner@example.com",
    "created_at": "2026-11-01T09:00:00Z",
    "created_by": "Author",
    "updated_at": "2026-11-01T09:00:00Z",
    "labels": ["area:api"],
    "dependency_count": 0,
    "dependent_count": 0,
    "comment_count": 0,
}


class DecisionBuilder:
    def __init__(self):
        self._record = copy.deepcopy(CLEAN)

    def with_id(self, id):
        self._record["id"] = id
        return self

    def with_title(self, title):
        self._record["title"] = title
        return self

    def with_description(self, description):
        self._record["description"] = description
        return self

    def with_labels(self, *labels):
        self._record["labels"] = list(labels)
        return self

    def with_notes(self, notes):
        self._record["notes"] = notes
        return self

    def with_created_at(self, created_at):
        self._record["created_at"] = created_at
        return self

    def with_issue_type(self, issue_type):
        self._record["issue_type"] = issue_type
        return self

    def with_status(self, status):
        self._record["status"] = status
        return self

    def in_progress(self):
        self._record["status"] = "in_progress"
        return self

    def closed_as(self, reason):
        self._record.update(
            status="closed",
            closed_at="2026-11-01T09:05:00Z",
            close_reason=reason,
        )
        return self

    def accepted(self):
        return self.closed_as("accepted")

    def superseded_by(self, id):
        self._record["dependencies"] = [
            {
                "issue_id": self._record["id"],
                "depends_on_id": id,
                "type": "supersedes",
                "created_at": "2026-11-01T09:06:00Z",
                "created_by": "Author",
                "metadata": "{}",
            }
        ]
        return self

    def build(self):
        return copy.deepcopy(self._record)


def decision():
    return DecisionBuilder()


def jsonl(*records):
    return "".join(json.dumps(record, ensure_ascii=False) + "\n" for record in records)
