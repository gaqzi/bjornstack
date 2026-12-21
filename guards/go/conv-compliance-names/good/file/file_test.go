package file_test

import (
	"testing"

	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/file"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order"
	"github.com/gaqzi/bjornstack/guards/go/conv-compliance-names/good/order/ordertest"
)

func TestRepository(t *testing.T) {
	ordertest.RepositoryTest(t, func(t *testing.T) order.Repository {
		t.Helper()
		return file.Repository{Dir: t.TempDir()}
	})
}

func TestNotifier(t *testing.T) {
	ordertest.NotifierTest(t, func(t *testing.T) order.Notifier {
		t.Helper()
		return file.Notifier{Path: t.TempDir() + "/sent.txt"}
	})
}
