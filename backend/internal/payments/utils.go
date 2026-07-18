package payments

// hashTo10Digits generates a deterministic 10-digit number from a string.
func hashTo10Digits(s string) int {
	h := uint64(0)
	for _, c := range s {
		h = h*31 + uint64(c)
	}
	return int(h%9000000000 + 1000000000)
}
