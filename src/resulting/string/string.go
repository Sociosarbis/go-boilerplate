package string

func adjacent(a, b byte) bool {
	return b == a+1 || b+25 == a || b+1 == a || a+25 == b
}

func resultingString(s string) string {
	n := len(s)
	bytes := make([]byte, 0, n)
	for i := 0; i < n; i++ {
		if len(bytes) == 0 || !adjacent(bytes[len(bytes)-1], s[i]) {
			bytes = append(bytes, s[i])
		} else {
			bytes = bytes[:len(bytes)-1]
		}
	}
	return string(bytes)
}
