// Package intrange holds the range checks behind the number coercers.
package intrange

// Fits reports whether an integer type with this many bits can hold n.
func Fits(n int64, bits uint, signed bool) bool {
	if signed {
		return n>>(bits-1) == n>>63
	}
	return n>>bits == 0
}

// FitsUint reports whether an integer type with this many bits can hold n.
func FitsUint(n uint64, bits uint, signed bool) bool {
	if signed {
		return n>>(bits-1) == 0
	}
	return n>>bits == 0
}
