package phonematch

import (
	"reflect"
	"testing"
)

// matcher is the common shape of every implementation.
type matcher struct {
	name string
	fn   func(string) []string
}

func allMatchers() []matcher {
	return []matcher{
		{"Regex", FindAllRegex},
		{"Parser", FindAllParser},
		{"Asm", FindAllAsm},
	}
}

func TestMatchers_Basic(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty", "", nil},
		{"no match", "hello world", nil},
		{
			"dashed single",
			"call 555-123-4567 today",
			[]string{"555-123-4567"},
		},
		{
			"parens single",
			"call (555) 123-4567 today",
			[]string{"(555) 123-4567"},
		},
		{
			"both formats",
			"a 111-222-3333 b (444) 555-6666 c",
			[]string{"111-222-3333", "(444) 555-6666"},
		},
		{
			"adjacent",
			"555-123-4567(999) 888-7777",
			[]string{"555-123-4567", "(999) 888-7777"},
		},
		{
			"wrong separators",
			"555.123.4567 and 555 123 4567 and (555)123-4567",
			nil,
		},
		{
			"at boundaries",
			"555-123-4567 and at end 999-888-7777",
			[]string{"555-123-4567", "999-888-7777"},
		},
	}

	for _, m := range allMatchers() {
		m := m
		t.Run(m.name, func(t *testing.T) {
			for _, tc := range tests {
				tc := tc
				t.Run(tc.name, func(t *testing.T) {
					got := m.fn(tc.input)
					if !reflect.DeepEqual(got, tc.want) {
						t.Errorf("input=%q\n got: %#v\nwant: %#v", tc.input, got, tc.want)
					}
				})
			}
		})
	}
}

func TestMatchers_AgainstGenerated(t *testing.T) {
	input, want := GenerateTestString(10*1024, 1)
	for _, m := range allMatchers() {
		m := m
		t.Run(m.name, func(t *testing.T) {
			got := m.fn(input)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: got %d matches, want %d", m.name, len(got), len(want))
				// show first divergence for debugging
				for i := 0; i < len(got) && i < len(want); i++ {
					if got[i] != want[i] {
						t.Errorf("first mismatch @ %d: got=%q want=%q", i, got[i], want[i])
						break
					}
				}
			}
		})
	}
}

func TestMatchers_Agree(t *testing.T) {
	// Cross-validate every implementation on a mix of inputs.
	for seed := int64(1); seed <= 5; seed++ {
		input, _ := GenerateTestString(4*1024, seed)
		var ref []string
		for _, m := range allMatchers() {
			got := m.fn(input)
			if ref == nil {
				ref = got
				continue
			}
			if !reflect.DeepEqual(got, ref) {
				t.Errorf("seed=%d %s diverges from reference (got %d, want %d)",
					seed, m.name, len(got), len(ref))
			}
		}
	}
}
