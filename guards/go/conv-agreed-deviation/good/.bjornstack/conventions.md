# Conventions

Passes c-pbp-review (v-agreed-deviation): the deviation that
status.go's nolint names is recorded here.

- deviation: enum-zero-unset
  packages: .
  why: zero is the unset state, so the enum starts at zero
  trigger: a state that needs a default other than unset
  review-by: 2099-01-01
