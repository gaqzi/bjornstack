// Package price is reached only by the black-box test in ../internal/test,
// and only through the price binary, so -coverpkg=./... alone reports it at
// 0%; script/cover merges the binary's coverage data in.
package price

// Gross adds VAT in basis points to a net amount in cents.
func Gross(netCents, vatBasisPoints int) int {
	return netCents + netCents*vatBasisPoints/10000
}

// Net removes VAT in basis points from a gross amount in cents, rounding
// towards zero. Nothing calls it: it is here so that the coverage report
// shows uncalled code at 0.0%.
func Net(grossCents, vatBasisPoints int) int {
	return grossCents * 10000 / (10000 + vatBasisPoints)
}
