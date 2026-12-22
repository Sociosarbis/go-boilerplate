package deletion2

func minDeletion(s string, k int) int {
	counter := [26]byte{}
	var count int
	for _, c := range s {
		counter[c-'a']++
	}
	for i := 0; i < 26; i++ {
		if counter[i] > 0 {
			count++
		}
	}
	if count <= k {
		return 0
	}
	countToCount := [17]byte{}
	for i := 0; i < 26; i++ {
		if counter[i] > 0 {
			countToCount[counter[i]]++
		}
	}
	var out int
	for i := 1; i < 17; i++ {
		for countToCount[i] > 0 && count > k {
			out += i
			count--
			countToCount[i]--
		}
	}
	return out
}
