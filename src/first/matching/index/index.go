package index

func firstMatchingIndex(s string) int {
	var l int
	r := len(s) - 1
	for l <= r {
		if s[l] == s[r] {
			return l
		}
		l++
		r--
	}
	return -1
}
