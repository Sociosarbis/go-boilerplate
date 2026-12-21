package equals

type state struct {
	i    int
	j    int
	rest int
}

func isChar(b byte) bool {
	return b >= 'a' && b <= 'z'
}

func dfs(bytes []byte, i, acc, temp int) []int {
	if i >= len(bytes) {
		return []int{acc + temp}
	}
	var out []int
	num := int(bytes[i] - '0')
	out = append(out, dfs(bytes, i+1, acc+temp+num, 0)...)
	out = append(out, dfs(bytes, i+1, acc+temp, num)...)
	if temp != 0 {
		out = append(out, dfs(bytes, i+1, acc, temp*10+num)...)
	}
	return out
}

func readNums(s string, i int) ([]int, int) {
	bytes := make([]byte, 0, 3)
	for ; i < len(s) && !isChar(s[i]); i++ {
		bytes = append(bytes, s[i])
	}
	count := len(bytes)
	return dfs(bytes, 0, 0, 0), count
}

func push(bfs []state, visited *[41][41][2][1000]bool, st state) []state {
	if st.rest >= 0 {
		if !visited[st.i][st.j][0][st.rest] {
			visited[st.i][st.j][0][st.rest] = true
			return append(bfs, st)
		}
	} else {
		if !visited[st.i][st.j][1][-st.rest] {
			visited[st.i][st.j][1][-st.rest] = true
			return append(bfs, st)
		}
	}
	return bfs
}

func possiblyEquals(s1 string, s2 string) bool {
	bfs := []state{
		{},
	}
	visited := [41][41][2][1000]bool{}
	visited[0][0][0][0] = true
	m, n := len(s1), len(s2)
	for len(bfs) != 0 {
		length := len(bfs)
		for i := 0; i < length; i++ {
			st := bfs[i]
			if st.rest == 0 {
				if st.i == m && st.j == n {
					return true
				}
				if st.i < m && st.j < n {
					if isChar(s1[st.i]) {
						if isChar(s2[st.j]) {
							if s1[st.i] == s2[st.j] {
								bfs = push(bfs, &visited, state{
									i: st.i + 1,
									j: st.j + 1,
								})
							}
						} else {
							nums, count := readNums(s2, st.j)
							for _, num := range nums {
								bfs = push(bfs, &visited, state{
									i:    st.i,
									j:    st.j + count,
									rest: -num,
								})
							}
						}
					} else {
						nums, count := readNums(s1, st.i)
						for _, num := range nums {
							bfs = push(bfs, &visited, state{
								i:    st.i + count,
								j:    st.j,
								rest: num,
							})
						}
					}
				}
			} else if st.rest > 0 {
				if st.j < n {
					if isChar(s2[st.j]) {
						for st.j < n && isChar(s2[st.j]) && st.rest > 0 {
							st.rest--
							st.j++
						}
						bfs = push(bfs, &visited, st)
					} else {
						nums, count := readNums(s2, st.j)
						for _, num := range nums {
							bfs = push(bfs, &visited, state{
								i:    st.i,
								j:    st.j + count,
								rest: st.rest - num,
							})
						}
					}
				}
			} else {
				if st.i < m {
					if isChar(s1[st.i]) {
						for st.i < m && isChar(s1[st.i]) && st.rest < 0 {
							st.rest++
							st.i++
						}
						bfs = push(bfs, &visited, st)
					} else {
						nums, count := readNums(s1, st.i)
						for _, num := range nums {
							bfs = push(bfs, &visited, state{
								i:    st.i + count,
								j:    st.j,
								rest: st.rest + num,
							})
						}
					}
				}
			}
		}
		bfs = bfs[length:]
	}
	return false
}
