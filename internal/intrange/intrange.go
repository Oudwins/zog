// Package intrange holds the range checks behind the number coercers.
//
// The //lean: comments are contracts. CI proves them for every input with go2lean, see CONTRIBUTING.md.
package intrange

// Fits reports whether an integer type with this many bits can hold n.
//
//lean:requires bits == 8 || bits == 16 || bits == 32 || bits == 64
//lean:ensures signed && bits == 8 ==> result == (-128 <= n && n <= 127)
//lean:ensures signed && bits == 16 ==> result == (-32768 <= n && n <= 32767)
//lean:ensures signed && bits == 32 ==> result == (-2147483648 <= n && n <= 2147483647)
//lean:ensures signed && bits == 64 ==> result
//lean:ensures !signed && bits == 8 ==> result == (0 <= n && n <= 255)
//lean:ensures !signed && bits == 16 ==> result == (0 <= n && n <= 65535)
//lean:ensures !signed && bits == 32 ==> result == (0 <= n && n <= 4294967295)
//lean:ensures !signed && bits == 64 ==> result == (0 <= n)
func Fits(n int64, bits uint, signed bool) bool {
	if signed {
		return n>>(bits-1) == n>>63
	}
	return n>>bits == 0
}

// FitsUint reports whether an integer type with this many bits can hold n.
//
//lean:requires bits == 8 || bits == 16 || bits == 32 || bits == 64
//lean:ensures signed && bits == 8 ==> result == (n <= 127)
//lean:ensures signed && bits == 16 ==> result == (n <= 32767)
//lean:ensures signed && bits == 32 ==> result == (n <= 2147483647)
//lean:ensures signed && bits == 64 ==> result == (n <= 9223372036854775807)
//lean:ensures !signed && bits == 8 ==> result == (n <= 255)
//lean:ensures !signed && bits == 16 ==> result == (n <= 65535)
//lean:ensures !signed && bits == 32 ==> result == (n <= 4294967295)
//lean:ensures !signed && bits == 64 ==> result
func FitsUint(n uint64, bits uint, signed bool) bool {
	if signed {
		return n>>(bits-1) == 0
	}
	return n>>bits == 0
}
