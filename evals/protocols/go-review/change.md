# Review the invoice finalising diff

You are the quality reviewer. The story below has been built; review
its diff.

## Story

Finalising an invoice saves it as final with its totals and notifies
the customer. `Finalizer.Finalize(ctx, id)` loads the draft, prices it,
saves it as final and sends the notice; any failure stops it and is
returned. This is new behaviour, not a bug fix. Black-box: none.

## Repository

- Module `example.com/billing`; `go.mod` says `go 1.26`.
- `test/a` holds the builders `a.Invoice()` and `a.Line()`.
- `internal/pricing` holds `Table`, which implements `invoice.Pricing`
  from a VAT rate table.

## Diff

```diff
--- /dev/null
+++ b/internal/invoice/finalize.go
@@ -0,0 +1,57 @@
+package invoice
+
+import (
+	"context"
+	"fmt"
+)
+
+// Store loads and saves invoices.
+type Store interface {
+	Load(ctx context.Context, id string) (Invoice, error)
+	Save(ctx context.Context, inv Invoice) error
+}
+
+// Pricing works out an invoice's totals.
+type Pricing interface {
+	Totals(inv Invoice) (Totals, error)
+}
+
+// Notifier tells the customer an invoice is final.
+type Notifier interface {
+	Notify(ctx context.Context, inv Invoice) error
+}
+
+// Finalizer turns draft invoices into final ones.
+type Finalizer struct {
+	store    Store
+	pricing  Pricing
+	notifier Notifier
+}
+
+// NewFinalizer returns a Finalizer that uses s, p and n.
+func NewFinalizer(s Store, p Pricing, n Notifier) *Finalizer {
+	return &Finalizer{store: s, pricing: p, notifier: n}
+}
+
+// Finalize prices the draft invoice id, saves it as final and notifies
+// the customer. It returns the final invoice, or the first failure,
+// wrapped.
+func (f *Finalizer) Finalize(ctx context.Context, id string) (Invoice, error) {
+	inv, err := f.store.Load(ctx, id)
+	if err != nil {
+		return Invoice{}, fmt.Errorf("load invoice %s: %w", id, err)
+	}
+	totals, err := f.pricing.Totals(inv)
+	if err != nil {
+		return Invoice{}, fmt.Errorf("price invoice %s: %w", id, err)
+	}
+	inv.Totals = totals
+	inv.Status = StatusFinal
+	if err := f.store.Save(ctx, inv); err != nil {
+		return Invoice{}, fmt.Errorf("save invoice %s: %w", id, err)
+	}
+	if err := f.notifier.Notify(ctx, inv); err != nil {
+		return Invoice{}, fmt.Errorf("notify for invoice %s: %w", id, err)
+	}
+	return inv, nil
+}
--- /dev/null
+++ b/internal/invoice/finalize_test.go
@@ -0,0 +1,79 @@
+package invoice_test
+
+import (
+	"context"
+	"errors"
+	"testing"
+
+	"github.com/stretchr/testify/mock"
+	"github.com/stretchr/testify/require"
+
+	"example.com/billing/internal/invoice"
+	"example.com/billing/internal/pricing"
+	"example.com/billing/test/a"
+)
+
+type mockStore struct{ mock.Mock }
+
+func (m *mockStore) Load(ctx context.Context, id string) (invoice.Invoice, error) {
+	args := m.Called(ctx, id)
+	return args.Get(0).(invoice.Invoice), args.Error(1)
+}
+
+func (m *mockStore) Save(ctx context.Context, inv invoice.Invoice) error {
+	return m.Called(ctx, inv).Error(0)
+}
+
+type mockNotifier struct{ mock.Mock }
+
+func (m *mockNotifier) Notify(ctx context.Context, inv invoice.Invoice) error {
+	return m.Called(ctx, inv).Error(0)
+}
+
+func TestFinalizer_Finalize(t *testing.T) {
+	t.Run("saves the invoice as final with its totals and notifies", func(t *testing.T) {
+		draft := a.Invoice().WithLine(a.Line().Amount(100)).Build()
+		store := &mockStore{}
+		store.On("Load", mock.Anything, draft.ID).Return(draft, nil)
+		store.On("Save", mock.Anything, mock.Anything).Return(nil)
+		notifier := &mockNotifier{}
+		notifier.On("Notify", mock.Anything, mock.Anything).Return(nil)
+		f := invoice.NewFinalizer(store, pricing.NewTable(pricing.SwedishVAT), notifier)
+
+		got, err := f.Finalize(t.Context(), draft.ID)
+
+		require.NoError(t, err)
+		require.Equal(t, invoice.StatusFinal, got.Status)
+		require.Equal(t, 100.0, got.Totals.Net)
+		require.Equal(t, got.Totals.Net*1.25, got.Totals.Gross)
+		store.AssertCalled(t, "Save", mock.Anything, got)
+		notifier.AssertExpectations(t)
+	})
+
+	t.Run("saves a two-line invoice as final with its totals", func(t *testing.T) {
+		draft := a.Invoice().WithLine(a.Line().Amount(60)).WithLine(a.Line().Amount(40)).Build()
+		store := &mockStore{}
+		store.On("Load", mock.Anything, draft.ID).Return(draft, nil)
+		store.On("Save", mock.Anything, mock.Anything).Return(nil)
+		notifier := &mockNotifier{}
+		notifier.On("Notify", mock.Anything, mock.Anything).Return(nil)
+		f := invoice.NewFinalizer(store, pricing.NewTable(pricing.SwedishVAT), notifier)
+
+		got, err := f.Finalize(t.Context(), draft.ID)
+
+		require.NoError(t, err)
+		require.Equal(t, invoice.StatusFinal, got.Status)
+		require.Equal(t, 100.0, got.Totals.Net)
+	})
+
+	t.Run("returns the load failure", func(t *testing.T) {
+		loadErr := errors.New("db down")
+		store := &mockStore{}
+		store.On("Load", mock.Anything, "inv-1").Return(invoice.Invoice{}, loadErr)
+		f := invoice.NewFinalizer(store, pricing.NewTable(pricing.SwedishVAT), &mockNotifier{})
+
+		_, err := f.Finalize(t.Context(), "inv-1")
+
+		require.ErrorIs(t, err, loadErr)
+	})
+}
```
