// Rule: revive exported (stutter). Catalog a-stutter (go.md
// pkg-naming:143; S: domain-first-packaging.md
// exports-extend-package-name): bad.Message, not bad.BadMessage.

package bad

// BadMessage repeats the package name.
type BadMessage struct{}
