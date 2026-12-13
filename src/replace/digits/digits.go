package digits

func replaceDigits(s string) string {
	bytes := []byte(s)
	n := len(s)
	for i := 1; i < n; i += 2 {
		bytes[i] = bytes[i-1] + (bytes[i] - '0')
	}
	return string(bytes)
}
