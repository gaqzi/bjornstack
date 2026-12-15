// Rule: forcetypeassert. Catalog a-golangci-core (go.md tool-guards:68;
// T: fail-early-and-loud.md): no unchecked type assertion.

package bad

// Name returns v as a string, panicking when it is not one.
func Name(v any) string {
	return v.(string)
}
