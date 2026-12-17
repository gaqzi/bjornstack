// Rule: musttag. Catalog a-wire-tags (go.md wire-tags:469; S:
// boundary-communication.md explicit-contract): every exported field of
// a marshalled struct has a tag. Uses encoding/json/v2 (go.md
// new-stdlib), which needs the functions setting in .golangci.yml.

package bad

import "encoding/json/v2"

// User is marshalled with no field tags.
type User struct {
	Name  string
	Email string
}

// Encode marshals u.
func Encode(u User) ([]byte, error) { return json.Marshal(u) }
