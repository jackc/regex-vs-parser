package phonematch

import "strings"

// FindAllParser scans s looking for either of the two supported phone number
// formats. It uses strings.IndexByte (which is SIMD-accelerated in the Go
// runtime) to jump quickly to the next candidate anchor byte, then validates
// the surrounding bytes.
//
// The anchor we pick is the "terminal" dash — the '-' immediately before the
// last four digits. Both supported formats end in "-NNNN":
//
//	NNN-NNN-NNNN      -> anchor is the dash at offset 7 from start
//	(NNN) NNN-NNNN    -> anchor is the dash at offset 9 from start
//
// This means one SIMD-accelerated IndexByte call skips over arbitrarily long
// runs of non-dash text in a single step.
func FindAllParser(s string) []string {
	var out []string
	n := len(s)
	// Rough density heuristic: phones are sparse. Pre-sizing avoids a chain of
	// slice-growth reallocations on larger inputs. Only allocate when the
	// input is big enough to benefit, so small inputs that match nothing
	// still return a nil slice.
	if n >= 256 {
		out = make([]string, 0, n/128+4)
	}
	start := 0
	for start < n {
		idx := strings.IndexByte(s[start:], '-')
		if idx < 0 {
			break
		}
		i := start + idx

		// Need 4 digits after the dash.
		if i+5 > n ||
			!isDigit(s[i+1]) || !isDigit(s[i+2]) || !isDigit(s[i+3]) || !isDigit(s[i+4]) {
			start = i + 1
			continue
		}
		// Need 3 digits immediately before the dash.
		if i < 3 ||
			!isDigit(s[i-1]) || !isDigit(s[i-2]) || !isDigit(s[i-3]) {
			start = i + 1
			continue
		}

		// Try paren format: "(NNN) NNN-NNNN" — anchor is at offset 9.
		if i >= 9 &&
			s[i-9] == '(' &&
			isDigit(s[i-8]) && isDigit(s[i-7]) && isDigit(s[i-6]) &&
			s[i-5] == ')' && s[i-4] == ' ' {
			out = append(out, s[i-9:i+5])
			start = i + 5
			continue
		}

		// Try dash format: "NNN-NNN-NNNN" — anchor is at offset 7.
		if i >= 7 &&
			s[i-4] == '-' &&
			isDigit(s[i-5]) && isDigit(s[i-6]) && isDigit(s[i-7]) {
			out = append(out, s[i-7:i+5])
			start = i + 5
			continue
		}

		start = i + 1
	}
	return out
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
