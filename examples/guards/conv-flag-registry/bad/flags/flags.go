package flags

// The flags below break v-flag-registry (docs/guards/go-catalog.md,
// "Conventions that unlock guards"; rows c-flag-test and
// b-flag-expiry).

// VATIncluded shows prices with VAT. It follows the convention.
//
//bs:flag expires=2027-03-01
const VATIncluded Flag = "vat-included"

// FreeShipping waives shipping over 500 SEK. Breaks c-flag-test: no
// test runs it through flagtest.OffOn.
//
//bs:flag expires=2027-06-01
const FreeShipping Flag = "free-shipping"

// Breaks b-flag-expiry: no expiry marker.
const NewBanner Flag = "new-banner"

// OldRounding rounds to whole kronor. Breaks b-flag-expiry: its
// expiry date has passed.
//
//bs:flag expires=2026-06-01
const OldRounding Flag = "old-rounding"
