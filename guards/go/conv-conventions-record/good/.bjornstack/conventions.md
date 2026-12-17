# Conventions

Passes c-old-forms-review (v-conventions-record): every entry has the
fixed fields and a review date still ahead.

- old-form: encoding/json v1
  packages: internal/billing
  why: v2 changes wire output
  trigger: a full pass over the billing API
  review-by: 2027-06-01

- exception: layout-cmd
  packages: .
  why: one binary, so main stays at the root
  trigger: a second binary
  review-by: 2027-12-01
