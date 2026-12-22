package appointment_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"example.com/clinic/internal/appointment"
)

func TestHasCountryCode_NumberWithoutPlusSignHasNone(t *testing.T) {
	got := appointment.HasCountryCode("0701234567")

	require.False(t, got, "expected a number without a plus sign to have no country code")
}
