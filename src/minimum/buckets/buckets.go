package buckets

func minimumBuckets(hamsters string) int {
	lastBucket := -2
	var out int
	n := len(hamsters)
	for i, h := range hamsters {
		if h == 'H' {
			if i == lastBucket+1 {
				continue
			}
			if i+1 < n && hamsters[i+1] == '.' {
				lastBucket = i + 1
				out++
				continue
			}
			if i > 0 && hamsters[i-1] == '.' {
				out++
				continue
			}
			return -1
		}
	}
	return out
}
