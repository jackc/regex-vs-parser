//go:build amd64

package phonematch

import "unsafe"

// findAllAsmRaw scans data[0..n) and writes (offset,length) int64 pairs to out.
// outCap is the number of int64 slots available (so each match needs 2).
// Returns the total int64 slots written.
// Implemented in asm_amd64.s.
//
//go:noescape
func findAllAsmRaw(data unsafe.Pointer, n int, out unsafe.Pointer, outCap int) int

// FindAllAsm is the AMD64-assembly implementation.
func FindAllAsm(s string) []string {
	n := len(s)
	if n == 0 {
		return nil
	}
	// Start with a small scratch buffer and grow if needed. Real-world inputs
	// have phone densities far below 1/12 bytes, so sizing for the worst case
	// wastes memory and trashes caches on large inputs.
	scratchSlots := n/64 + 8
	scratch := make([]int64, 2*scratchSlots)
	dataPtr := unsafe.Pointer(unsafe.StringData(s))

	var wrote int
	for {
		outPtr := unsafe.Pointer(&scratch[0])
		wrote = findAllAsmRaw(dataPtr, n, outPtr, len(scratch))
		// If we filled the buffer, we may have lost overflowed matches. Grow
		// and retry. In practice this path almost never executes.
		if wrote < len(scratch) {
			break
		}
		scratch = make([]int64, 2*len(scratch))
	}

	if wrote == 0 {
		return nil
	}
	matches := wrote / 2
	out := make([]string, matches)
	for i := 0; i < matches; i++ {
		start := int(scratch[2*i])
		length := int(scratch[2*i+1])
		out[i] = s[start : start+length]
	}
	return out
}
