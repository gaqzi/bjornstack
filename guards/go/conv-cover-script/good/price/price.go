// Package price is reached only by the black-box tests in ../internal/test,
// so
// plain -cover reports it at 0% and -coverpkg=./... reports it covered.
package price

// Gross adds VAT in basis points to a net amount in cents.
func Gross(netCents, vatBasisPoints int) int {
	return netCents + netCents*vatBasisPoints/10000
}
