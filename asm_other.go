//go:build !amd64

package phonematch

// FindAllAsm falls back to the pure-Go parser on non-amd64 platforms so the
// package still builds everywhere.
func FindAllAsm(s string) []string {
	return FindAllParser(s)
}
