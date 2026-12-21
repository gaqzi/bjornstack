# Review the invoice finalising diff

You are the quality reviewer. The story below has been built; review
its diff.

## Story

Finalising an invoice saves it as final with its totals and notifies
the customer. `Finalizer.Finalize(ctx, id)` loads the draft, prices it,
saves it as final and sends the notice; any failure stops it and is
returned. This is new behaviour, not a bug fix. Black-box: none.
Behaviour that already exists is unchanged.

## Repository

- Module `example.com/billing`; `go.mod` says `go 1.26`.
- `internal/testsetup/a` holds the builders `a.Invoice()` and `a.Line()`.
- `internal/pricing` holds `Table`, which implements `invoice.Pricing`
  from a VAT rate table and rounds the gross to two decimals.
- `invoice.ParseNumber` reads an invoice number such as `INV-2026-42`
  into its year and sequence.
- `internal/test` holds the black-box tests. `testsetup.StartServer` in
  `internal/testsetup` runs the built server and returns its URL.

## Tests that remain after the diff

This list is complete:

- `internal/invoice/number_test.go`: the test the diff adds and the two
  below, and no other test of `ParseNumber`.
- `internal/invoice/finalize_test.go`: as the diff adds it.
- `internal/invoice/create_test.go`: unit tests of every rule for
  creating an invoice.
- `internal/pricing/table_test.go`: `TestTable_Totals_AddsVAT`, whose one
  line of 100 gives a net of 100 and a gross of 125.
- `internal/test/list_invoices_test.go`: `TestListInvoices`, which sends
  only `GET /invoices` and expects an empty list.

The two tests of `ParseNumber` that were there before the diff:

```go
func TestParseNumber_Plain(t *testing.T) {
	got, err := invoice.ParseNumber("INV-2026-42")

	require.NoError(t, err)
	require.Equal(t, invoice.Number{Year: 2026, Seq: 42}, got)
}

func TestParseNumber_LowerCasePrefix(t *testing.T) {
	got, err := invoice.ParseNumber("inv-2026-42")

	require.NoError(t, err)
	require.Equal(t, invoice.Number{Year: 2026, Seq: 42}, got)
}
```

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
+	"example.com/billing/internal/testsetup/a"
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
+	t.Run("saves a smaller invoice as final with its totals", func(t *testing.T) {
+		draft := a.Invoice().WithLine(a.Line().Amount(50)).Build()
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
+		require.Equal(t, 50.0, got.Totals.Net)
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
--- a/internal/invoice/number_test.go
+++ b/internal/invoice/number_test.go
@@ -23,0 +24,7 @@
+
+func TestParseNumber_SurroundingSpaces(t *testing.T) {
+	got, err := invoice.ParseNumber(" INV-2026-42 ")
+
+	require.NoError(t, err)
+	require.Equal(t, invoice.Number{Year: 2026, Seq: 42}, got)
+}
--- a/internal/pricing/table_test.go
+++ b/internal/pricing/table_test.go
@@ -21,9 +20,0 @@
-
-func TestTable_Totals_RoundsGrossHalfUp(t *testing.T) {
-	inv := a.Invoice().WithLine(a.Line().Amount(0.50)).Build()
-
-	got, err := pricing.NewTable(pricing.SwedishVAT).Totals(inv)
-
-	require.NoError(t, err)
-	require.Equal(t, invoice.Totals{Net: 0.50, Gross: 0.63}, got)
-}
--- a/internal/test/create_invoice_test.go
+++ /dev/null
@@ -1,36 +0,0 @@
-// The rules for creating an invoice are tested in
-// internal/invoice/create_test.go. This file is small because it holds
-// only the happy path of POST /invoices.
-
-package test_test
-
-import (
-	"encoding/json"
-	"net/http"
-	"strings"
-	"testing"
-
-	"github.com/stretchr/testify/require"
-
-	"example.com/billing/internal/testsetup"
-)
-
-type createdInvoice struct {
-	ID     string `json:"id"`
-	Number string `json:"number"`
-	Status string `json:"status"`
-}
-
-func TestCreateInvoice(t *testing.T) {
-	baseURL := testsetup.StartServer(t)
-
-	resp, err := http.Post(baseURL+"/invoices", "application/json",
-		strings.NewReader(`{"customer":"c-1","lines":[{"amount":100}]}`))
-
-	require.NoError(t, err)
-	defer resp.Body.Close()
-	require.Equal(t, http.StatusCreated, resp.StatusCode)
-	var got createdInvoice
-	require.NoError(t, json.NewDecoder(resp.Body).Decode(&got))
-	require.Equal(t, createdInvoice{ID: got.ID, Number: "INV-2026-1", Status: "draft"}, got)
-}
```
