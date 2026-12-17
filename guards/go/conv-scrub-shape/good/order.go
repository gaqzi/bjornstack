package good

// Batches splits an order into batches of size. Past the boundary, so
// G115 does not run here: Qty was range-checked in scrubOrder, and
// size is a positive constant at every call site.
func Batches(o Order, size int) int32 {
	return int32(int(o.Qty) / size)
}
