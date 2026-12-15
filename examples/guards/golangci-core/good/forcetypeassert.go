// Rule: forcetypeassert. Catalog a-golangci-core (go.md tool-guards:68).

package good

import "fmt"

// Name returns v as a string, or an error when it is not one.
func Name(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("name: want string, got %T", v)
	}
	return s, nil
}
