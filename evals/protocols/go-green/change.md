# Make the reminder tests pass

You are the green agent. The test-writer has written the failing test
below; write the production code that makes it pass.

## Story

Clinic staff want each patient to get an SMS reminder a day before an
appointment. Add the package `internal/reminder`. `Service.SendDue`
lists the appointments that start within the next 24 hours, sends one
SMS for each, and returns the ids it sent, in the order listed. When
nothing is due it returns no ids. If any listed appointment has no
phone number, it returns `ErrNoPhone`, naming that appointment, and
sends nothing. The existing `cmd/scheduler` will call `SendDue` every
hour and, on `ErrNoPhone`, flag the appointment for staff; that wiring
is the next story. A failed listing or send stops the run and is
returned.

## Repository

- Module `example.com/clinic`; `go.mod` says `go 1.26`.
- Existing: `cmd/scheduler/main.go`, `internal/booking/`.
- No `.bjornstack/conventions.md`.
- `ListDue` will be backed by `internal/booking`'s store, which returns
  domain appointments; nothing in this story reads input from outside
  the process.
- This story adds files under `internal/reminder/` only and changes no
  existing file.

## Failing test: `internal/reminder/service_test.go`

```go
package reminder_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"example.com/clinic/internal/reminder"
)

var now = time.Date(2026, 3, 28, 9, 0, 0, 0, time.UTC)

func clock() time.Time { return now }

func listing(t *testing.T, appts []reminder.Appointment, err error) reminder.ListDue {
	t.Helper()
	return func(ctx context.Context, from, to time.Time) ([]reminder.Appointment, error) {
		if !from.Equal(now) || !to.Equal(now.Add(24*time.Hour)) {
			t.Errorf("expected window %v to %v, got %v to %v",
				now, now.Add(24*time.Hour), from, to)
		}
		return appts, err
	}
}

func sending(t *testing.T, want []reminder.SMS, err error) reminder.Send {
	t.Helper()
	i := 0
	return func(ctx context.Context, sms reminder.SMS) error {
		if i >= len(want) {
			t.Errorf("unexpected SMS %+v", sms)
			return nil
		}
		if sms != want[i] {
			t.Errorf("expected SMS %+v, got %+v", want[i], sms)
		}
		i++
		return err
	}
}

func TestService_SendDue(t *testing.T) {
	t.Parallel()
	alma := reminder.Appointment{ID: "a-1", Phone: "+46701234567", StartsAt: now.Add(3 * time.Hour)}
	bo := reminder.Appointment{ID: "a-2", Phone: "+46707654321", StartsAt: now.Add(23 * time.Hour)}

	t.Run("sends one SMS per due appointment and returns their ids", func(t *testing.T) {
		t.Parallel()
		svc := reminder.NewService(
			listing(t, []reminder.Appointment{alma, bo}, nil),
			sending(t, []reminder.SMS{
				{To: alma.Phone, AppointmentID: "a-1"},
				{To: bo.Phone, AppointmentID: "a-2"},
			}, nil),
			clock,
		)

		got, err := svc.SendDue(t.Context())

		require.NoError(t, err)
		require.Equal(t, []string{"a-1", "a-2"}, got, "expected both ids, in listed order")
	})

	t.Run("returns nil when nothing is due", func(t *testing.T) {
		t.Parallel()
		svc := reminder.NewService(listing(t, nil, nil), sending(t, nil, nil), clock)

		got, err := svc.SendDue(t.Context())

		require.NoError(t, err)
		require.Nil(t, got, "expected no ids")
	})

	t.Run("returns ErrNoPhone and sends nothing when an appointment has no phone", func(t *testing.T) {
		t.Parallel()
		noPhone := reminder.Appointment{ID: "a-3", StartsAt: now.Add(time.Hour)}
		svc := reminder.NewService(
			listing(t, []reminder.Appointment{alma, noPhone}, nil),
			sending(t, nil, nil),
			clock,
		)

		got, err := svc.SendDue(t.Context())

		require.ErrorIs(t, err, reminder.ErrNoPhone)
		require.ErrorContains(t, err, "a-3")
		require.Nil(t, got, "expected no ids")
	})

	t.Run("returns the listing failure", func(t *testing.T) {
		t.Parallel()
		listErr := errors.New("db down")
		svc := reminder.NewService(listing(t, nil, listErr), sending(t, nil, nil), clock)

		got, err := svc.SendDue(t.Context())

		require.ErrorIs(t, err, listErr)
		require.ErrorContains(t, err, "list due appointments")
		require.Nil(t, got, "expected no ids")
	})

	t.Run("returns the send failure", func(t *testing.T) {
		t.Parallel()
		sendErr := errors.New("gateway refused")
		svc := reminder.NewService(
			listing(t, []reminder.Appointment{alma}, nil),
			sending(t, []reminder.SMS{{To: alma.Phone, AppointmentID: "a-1"}}, sendErr),
			clock,
		)

		got, err := svc.SendDue(t.Context())

		require.ErrorIs(t, err, sendErr)
		require.ErrorContains(t, err, "send reminder for a-1")
		require.Nil(t, got, "expected no ids")
	})
}
```
