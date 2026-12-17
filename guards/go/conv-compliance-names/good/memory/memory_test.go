package memory_test

import (
	"testing"

	"example.com/guards/conv-compliance-names/good/memory"
	"example.com/guards/conv-compliance-names/good/order"
	"example.com/guards/conv-compliance-names/good/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(_ *testing.T) order.Repository { return memory.NewRepository() })
}

func TestNotifier(t *testing.T) {
	ordertest.NotifierTest(t, func(_ *testing.T) order.Notifier { return &memory.Notifier{} })
}
