// Package appointment holds the rules of a booked appointment.
package appointment

import "strings"

// HasCountryCode says whether phone starts with a country code, as
// "+46701234567" does.
func HasCountryCode(phone string) bool {
	return strings.HasPrefix(phone, "+")
}
