package a_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites/testdata/fixture/internal/testsetup/a"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites/testdata/fixture/store"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/suites/testdata/fixture/store/storetest"
)

func TestStore(t *testing.T) {
	storetest.StoreTest(t, func(t *testing.T) store.Store { return a.Store{} })
}
