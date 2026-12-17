// Package bad renders a report; its tests write where they should not.
package bad

import "fmt"

// Render returns the report page for a total in cents.
func Render(totalCents int) []byte {
	return fmt.Appendf(nil, "<p>total %d.%02d</p>\n", totalCents/100, totalCents%100)
}
