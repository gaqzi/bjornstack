// Package above sits above the edge.
package above

import (
	"errors"
	"fmt"
)

var errBase = errors.New("base")

func verbs(err error, n int, s string) []error {
	return []error{
		fmt.Errorf("load: %w", err),
		fmt.Errorf("load: %v", err),            // want `error passed with %v outside a //bs:edge package`
		fmt.Errorf("load %s: %s", s, err),      // want `error passed with %s outside`
		fmt.Errorf("load %d: %+v", n, errBase), // want `error passed with %v outside`
		fmt.Errorf("load %v %s", n, s),
		fmt.Errorf("load %[1]v", err),
	}
}
