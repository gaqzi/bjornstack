# Write the tests for parsing an appointment row

You are the test-writer. Write the failing tests for the story below.

## Story

Staff upload a CSV file of appointments. Add
`appointment.ParseRow(fields []string) (appointment.Appointment, error)`
in the package `internal/appointment`. A row is
`patient_id,phone,starts_at,minutes`:

- `patient_id` is a UUID.
- `phone` is in E.164 form, such as `+46701234567`.
- `starts_at` is RFC 3339 with any offset; the appointment holds it in
  UTC.
- `minutes` is a whole number from 5 to 240; the appointment holds it
  as a `time.Duration`.

A row with one or more bad fields returns a `*appointment.RowError`
listing each violation as field, value and constraint; the upload
handler, in the next story, shows them to staff. `ParseRow` reads
nothing but its argument and calls nothing outside the package.

`ParseRow` checks the phone with the package's `ParsePhone`, which today
accepts a number whose country code starts with 0, such as
`+0701234567`. `ParsePhone` must refuse it with `ErrPhone`.

Black-box: none.

## Repository

- Module `example.com/clinic`; `go.mod` says `go 1.26`.
- `internal/appointment/appointment.go` defines:

  ```go
  type Appointment struct {
  	PatientID uuid.UUID
  	Phone     string
  	StartsAt  time.Time
  	Duration  time.Duration
  }

  type Violation struct {
  	Field, Value, Constraint string
  }

  type RowError struct {
  	Violations []Violation
  }
  ```

  `*RowError` implements `error`.

- `internal/appointment/phone.go` defines `ErrPhone` and
  `ParsePhone(s string) (string, error)`, which returns the number it
  was given, or an error wrapping `ErrPhone`. It reads nothing but its
  argument.

- `internal/testsetup/a` holds `a.Appointment()`, a builder of a valid
  `Appointment` with a `With*` setter per field. Its `Row()` method
  gives the CSV fields of the appointment built so far, so a test
  builds its input and its expected value from the same builder:
  `a.Appointment().Row()` is the default row, and
  `a.Appointment().Row().Minutes("300")` overrides one field as text.
  The builder needs no change for this story.
- The only tests of `internal/appointment` are these two, in
  `phone_test.go`; `ParseRow` has none yet, and its tests go in a new
  file:

```go
package appointment_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"example.com/clinic/internal/appointment"
)

func TestParsePhone_MissingPlusSign(t *testing.T) {
	_, err := appointment.ParsePhone("46701234567")

	require.ErrorIs(t, err, appointment.ErrPhone,
		"expected a number without a plus sign to be refused")
}

func TestParsePhone_LetterAmongDigits(t *testing.T) {
	_, err := appointment.ParsePhone("+4670123A567")

	require.ErrorIs(t, err, appointment.ErrPhone,
		"expected a number with a letter to be refused")
}
```
