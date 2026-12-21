# Conventions

Passes c-pbp-review (v-agreed-deviation): the deviation that
containedctx.go's nolint names is recorded here.

- deviation: ctx-adapter
  packages: .
  why: io.Reader takes no ctx, so the adapter holds it for one call
  trigger: a way to stop io.Copy on ctx that stores no ctx
  review-by: 2099-01-01
