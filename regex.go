package phonematch

import "regexp"

// phoneRegex matches the two supported formats:
//   - NNN-NNN-NNNN
//   - (NNN) NNN-NNNN
var phoneRegex = regexp.MustCompile(`\(\d{3}\) \d{3}-\d{4}|\d{3}-\d{3}-\d{4}`)

// FindAllRegex returns every phone number in s using a regular expression.
func FindAllRegex(s string) []string {
	return phoneRegex.FindAllString(s, -1)
}
