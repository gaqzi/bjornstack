package memory_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/memory"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/bad/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(t *testing.T) order.Repository { return memory.NewRepository() })
}
