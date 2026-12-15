package a

// Production code is never checked, whatever its control flow.
func Sign(n int) int {
	if n < 0 {
		return -1
	}
	return 1
}
