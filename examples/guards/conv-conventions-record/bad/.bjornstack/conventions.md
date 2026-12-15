# Conventions

Breaks c-old-forms-review (docs/guards/go-catalog.md,
v-conventions-record): entries without the fixed fields, one past its
review date, and one in no known kind. Source:
strategies/recorded-old-forms.md keep-conventions-record and
review-record-periodically.

- old-form: encoding/json v1
  packages: internal/billing
  why: v2 changes wire output
  trigger: a full pass over the billing API
  review-by: 2026-06-01

- old-form: github.com/google/uuid
  why: ids are UUIDv4 in the partner contract
  trigger: the partner accepts UUIDv7

- layout-cmd: main stays at the root for the single binary
