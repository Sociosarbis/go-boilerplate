package string

func isPrefixString(s string, words []string) bool {
	var i int
	n := len(s)
	for _, word := range words {
		if len(word) <= n-i {
			if word != s[i:i+len(word)] {
				return false
			}
			i += len(word)
			if i == n {
				break
			}
		} else {
			return false
		}
	}
	return i == n
}
