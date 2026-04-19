package phonematch

import (
	"fmt"
	"math/rand"
	"strings"
)

var loremWords = strings.Fields(`lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod
tempor incididunt ut labore et dolore magna aliqua ut enim ad minim veniam quis
nostrud exercitation ullamco laboris nisi ut aliquip ex ea commodo consequat
duis aute irure dolor in reprehenderit in voluptate velit esse cillum dolore eu
fugiat nulla pariatur excepteur sint occaecat cupidatat non proident sunt in
culpa qui officia deserunt mollit anim id est laborum sed ut perspiciatis unde
omnis iste natus error sit voluptatem accusantium doloremque laudantium totam
rem aperiam eaque ipsa quae ab illo inventore veritatis et quasi architecto
beatae vitae dicta sunt explicabo nemo enim ipsam voluptatem quia voluptas sit
aspernatur aut odit aut fugit sed quia consequuntur magni dolores eos qui
ratione voluptatem sequi nesciunt neque porro quisquam est qui dolorem ipsum
quia dolor sit amet consectetur adipisci velit sed quia non numquam eius modi
tempora incidunt ut labore et dolore magnam aliquam quaerat voluptatem`)

// GenerateTestString produces a lorem-ipsum style string of approximately
// minSize bytes containing a randomized mix of US phone numbers in the two
// supported formats: "555-555-5555" and "(555) 555-5555".
//
// The returned string and the slice of phone numbers it contains are returned
// separately so that tests can verify the matchers find every embedded number.
// The seed makes the output deterministic so tests and benchmarks see the same
// input.
func GenerateTestString(minSize int, seed int64) (string, []string) {
	r := rand.New(rand.NewSource(seed))
	var b strings.Builder
	var phones []string
	b.Grow(minSize + 128)

	for b.Len() < minSize {
		// Emit a clump of lorem words.
		words := 4 + r.Intn(12)
		for i := 0; i < words; i++ {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(loremWords[r.Intn(len(loremWords))])
		}
		// Punctuate occasionally so numbers land in realistic contexts.
		switch r.Intn(4) {
		case 0:
			b.WriteByte('.')
		case 1:
			b.WriteByte(',')
		}

		// Roughly every couple of clumps, drop in a phone number.
		if r.Intn(3) == 0 {
			p := randomPhone(r)
			b.WriteByte(' ')
			b.WriteString(p)
			phones = append(phones, p)
		}

		if r.Intn(6) == 0 {
			b.WriteByte('\n')
		}
	}

	return b.String(), phones
}

func randomPhone(r *rand.Rand) string {
	// Area codes don't start with 0 or 1 in the NANP; exchange codes likewise.
	// We don't need full NANP validity — just enough variety.
	area := 200 + r.Intn(800)
	exch := 200 + r.Intn(800)
	sub := r.Intn(10000)
	if r.Intn(2) == 0 {
		return fmt.Sprintf("%03d-%03d-%04d", area, exch, sub)
	}
	return fmt.Sprintf("(%03d) %03d-%04d", area, exch, sub)
}
