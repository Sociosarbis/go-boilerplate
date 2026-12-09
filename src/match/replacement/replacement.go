package replacement

func matchReplacement(s string, sub string, mappings [][]byte) bool {
	m := [75][75]bool{}
	for _, mapping := range mappings {
		m[mapping[0]-'0'][mapping[1]-'0'] = true
	}
loop:
	for i := len(s) - len(sub); i >= 0; i-- {
		for j, b := range sub {
			if s[i+j] == byte(b) || m[b-'0'][s[i+j]-'0'] {
				continue
			}
			continue loop
		}
		return true
	}
	return false
}
