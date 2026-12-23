package sum

func findNext(s string, from int, c byte) int {
	n := len(s)
	i := from
	for ; i < n; i++ {
		if s[i] == c {
			break
		}
	}
	return i
}

func appealSum(s string) int64 {
	var out int64
	n := len(s)
	var c byte = 'a'
	for ; c <= 'z'; c++ {
		var i int
		from := findNext(s, i, c)
		for from != n {
			out += int64(n-from) * int64(from-i+1)
			i = from + 1
			from = findNext(s, i, c)
		}
	}
	return out
}
