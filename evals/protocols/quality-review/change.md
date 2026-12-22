# Review the invoicing feature's diff

You are the quality reviewer. The two stories below have been built;
review the feature's diff.

## Story 1: finalise an invoice, in Go

Finalising an invoice saves it as final with its totals and notifies
the customer. `Finalizer.Finalize(ctx, id)` loads the draft, prices it,
saves it as final and sends the notice; any failure stops it and is
returned. The month-end job, which another team owns, calls it. This is
new behaviour, not a bug fix. Black-box: none.
Behaviour that already exists is unchanged.

## Story 2: remind a customer of an unpaid invoice, in Python

`remind(invoice_id, channel)` in `reminders/send.py` asks the ledger
when the invoice was due, sends a reminder through the channel and
returns its cost in cents. The reminder names the UTC day the invoice was
due and the whole days since. `is_unknown_invoice(failure)` is true for
the failure `remind` raises when the ledger has no such invoice. The
nightly job, which another team owns, calls both. This is new behaviour,
not a bug fix. Black-box: none.

## Repository

- Module `example.com/billing`; `go.mod` says `go 1.26`.
- `internal/testsetup/a` holds the builders `a.Invoice()` and `a.Line()`.
- `internal/pricing` holds `Table`, which implements `invoice.Pricing`
  from a VAT rate table and rounds the gross to two decimals, and
  `Exempt`, which implements it for customers who pay no VAT.
- `invoice.ParseNumber` reads an invoice number such as `INV-2026-42`
  into its year and sequence.
- `internal/test` holds the black-box tests. `testsetup.StartServer` in
  `internal/testsetup` runs the built server and returns its URL.
- `reminders/` is Python 3.12, standard library only. `EmailChannel` in
  `reminders/email.py` and `LetterChannel` in `reminders/letter.py` extend
  `Channel`; each defines `send` and nothing else, and the diff changes
  neither file.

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
- `reminders/` has no tests.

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
--- a/reminders/send.py
+++ b/reminders/send.py
@@ -1,8 +1,12 @@
 """Reminds customers of invoices they have not paid."""
 
+import json
+import urllib.request
 from abc import ABC, abstractmethod
 from dataclasses import dataclass
-from datetime import date
+from datetime import UTC, date, datetime
+
+LEDGER_URL = "https://ledger.example.com"
 
 
 @dataclass(frozen=True)
@@ -18,3 +22,49 @@ class Channel(ABC):
     @abstractmethod
     def send(self, reminder):
         """Take the reminder to the customer."""
+
+    @abstractmethod
+    def cost_cents(self, reminder):
+        """Return what sending the reminder costs, in cents."""
+
+
+class Ledger:
+    """The bookkeeping service, which another company runs."""
+
+    def __init__(self, base_url):
+        self._base_url = base_url
+
+    def due_at(self, invoice_id):
+        """Return when the invoice is due, with the customer's offset."""
+        try:
+            with urllib.request.urlopen(
+                f"{self._base_url}/invoices/{invoice_id}"
+            ) as response:
+                return datetime.fromisoformat(json.load(response)["due_at"])
+        except (OSError, ValueError, KeyError) as err:
+            err.add_note(f"read due time of invoice {invoice_id}")
+            raise
+
+
+def days_unpaid(due_at):
+    """Count the whole days since the invoice was due."""
+    return (datetime.now(UTC) - due_at).days
+
+
+def due_day(due_at):
+    """Name the UTC day the invoice was due."""
+    return due_at.date()
+
+
+def is_unknown_invoice(failure):
+    """Tell a missing invoice from any other failure of the ledger."""
+    return "Not Found" in str(failure)
+
+
+def remind(invoice_id, channel):
+    """Send a reminder of the invoice and return its cost in cents."""
+    ledger = Ledger(LEDGER_URL)
+    due_at = ledger.due_at(invoice_id)
+    reminder = Reminder(invoice_id, days_unpaid(due_at), due_day(due_at))
+    channel.send(reminder)
+    return channel.cost_cents(reminder)
```
