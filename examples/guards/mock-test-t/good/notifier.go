// Package good sends a welcome mail through a Mailer; its test follows
// languages/go.md coord-doubles (catalog row b-mock-test-t,
// docs/guards/go-catalog.md).
package good

import "fmt"

// Mailer sends mail.
type Mailer interface {
	Send(to, subject string) error
}

// Welcome mails a new user.
func Welcome(m Mailer, email string) error {
	if err := m.Send(email, "Welcome"); err != nil {
		return fmt.Errorf("send welcome to %s: %w", email, err)
	}
	return nil
}
