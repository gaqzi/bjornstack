module example.com/shop

go 1.27

require (
	example.com/shop/nested v0.0.0
	example.com/shop/v2 v2.0.0
	example.com/shopping v0.0.0
)

replace (
	example.com/shop/nested => ./nested
	example.com/shop/v2 => ./v2
	example.com/shopping => ./shopping
)
