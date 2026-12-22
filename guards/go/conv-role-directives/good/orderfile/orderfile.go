// Package orderfile reads orders kept as one file of SKUs each. It is
// the edge to the file system.
//
//bs:edge
package orderfile

import (
	"fmt"
	"os"
	"strings"

	"github.com/gaqzi/bjornstack/guards/go/conv-role-directives/good/order"
)

// Repository reads <dir>/<id>.
type Repository struct{ Dir string }

// SKUs returns the SKUs of the order with the id. A file with none fails
// with order.ErrEmpty; a file-system failure is text only.
func (r Repository) SKUs(id string) ([]string, error) {
	// The id is not trusted: a root refuses one that leads out of Dir,
	// which joining the paths would follow.
	root, err := os.OpenRoot(r.Dir)
	if err != nil {
		return nil, fmt.Errorf("read order %s: %v", id, err)
	}
	defer func() { _ = root.Close() }()
	b, err := root.ReadFile(id)
	if err != nil {
		return nil, fmt.Errorf("read order %s: %v", id, err)
	}
	skus := strings.Fields(string(b))
	if len(skus) == 0 {
		return nil, fmt.Errorf("read order %s: %w", id, order.ErrEmpty)
	}
	return skus, nil
}
