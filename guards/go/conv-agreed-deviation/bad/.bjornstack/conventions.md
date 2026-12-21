# Conventions

Breaks c-pbp-review (v-agreed-deviation) only by what it lacks: the
agreement that status.go's nolint names, set-once, is not here.

- deviation: cache-read-mostly
  packages: .
  why: a read-mostly cache that is filled once
  trigger: a second writer of the cache
  review-by: 2099-01-01
