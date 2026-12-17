package disk

import "testing"

func TestStore(t *testing.T) {
	_, _ = (&Store{}).Get(1)
}
