package memory_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/memory"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(_ *testing.T) order.Repository { return memory.NewRepository() })
}

func TestNotifier(t *testing.T) {
	ordertest.NotifierTest(t, func(_ *testing.T) order.Notifier { return &memory.Notifier{} })
}
