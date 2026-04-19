package phonematch

import "testing"

// benchInputs returns a deterministic set of inputs sized for benchmarking.
// The 10KB input is the canonical size called for by this project; the others
// exist so we can watch how each matcher scales.
func benchInputs() []struct {
	name string
	data string
} {
	return []struct {
		name string
		data string
	}{
		{"1KB", mustGen(1024, 1)},
		{"10KB", mustGen(10*1024, 1)},
		{"100KB", mustGen(100*1024, 1)},
	}
}

func mustGen(size int, seed int64) string {
	s, _ := GenerateTestString(size, seed)
	return s
}

func BenchmarkRegex(b *testing.B) {
	for _, in := range benchInputs() {
		in := in
		b.Run(in.name, func(b *testing.B) {
			b.SetBytes(int64(len(in.data)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = FindAllRegex(in.data)
			}
		})
	}
}

func BenchmarkParser(b *testing.B) {
	for _, in := range benchInputs() {
		in := in
		b.Run(in.name, func(b *testing.B) {
			b.SetBytes(int64(len(in.data)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = FindAllParser(in.data)
			}
		})
	}
}

func BenchmarkAsm(b *testing.B) {
	for _, in := range benchInputs() {
		in := in
		b.Run(in.name, func(b *testing.B) {
			b.SetBytes(int64(len(in.data)))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = FindAllAsm(in.data)
			}
		})
	}
}
