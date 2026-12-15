package memory_test

import (
	"testing"

	"example.com/guards/conv-compliance-names/bad/memory"
	"example.com/guards/conv-compliance-names/bad/order"
	"example.com/guards/conv-compliance-names/bad/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(t *testing.T) order.Repository { return memory.NewRepository() })
}
