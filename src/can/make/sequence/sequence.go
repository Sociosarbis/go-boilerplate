package sequence

func canMakeSubsequence(s string, t string) bool {
	n := len(s)
	m := len(t)
	if n > m {
		return false
	}
	var b int
	a := m
	for i := 0; i < m; i++ {
		if t[i] == s[0] {
			a = i
			break
		}
	}
	for i := 1; i < n; i++ {
		na := m
		for j := a + 1; j < m; j++ {
			if s[i] == t[j] {
				na = j
				break
			}
		}
		nb := m
		for j := b + 1; j < m; j++ {
			if s[i] == t[j] {
				nb = j
				break
			}
		}
		if a+1 < nb {
			b = a + 1
		} else {
			b = nb
		}
		a = na
	}
	return a < m || b < m
}
