// Rule: musttag. Catalog a-wire-tags (go.md wire-tags:469; S:
// boundary-communication.md explicit-contract).

package good

import "encoding/json/v2"

// User is marshalled with every exported field tagged.
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Encode marshals u.
func Encode(u User) ([]byte, error) { return json.Marshal(u) }
