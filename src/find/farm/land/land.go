package land

func findFarmland(land [][]int) [][]int {
	var stack [][2]int
	var out [][]int
	m, n := len(land), len(land[0])
	for i, row := range land {
		for j, value := range row {
			if value == 1 {
				if (j == 0 || row[j-1] == 0) && (i == 0 || land[i-1][j] == 0) {
					stack = append(stack, [2]int{i, j})
				}
				if (j+1 == n || row[j+1] == 0) && (i+1 == m || land[i+1][j] == 0) {
					for k := len(stack) - 1; k >= 0; k-- {
						top := stack[k]
						if top[0] <= i && top[1] <= j {
							out = append(out, []int{top[0], top[1], i, j})
							copy(stack[k:], stack[k+1:])
							stack = stack[:len(stack)-1]
							break
						}
					}
				}
			}
		}
	}
	return out
}
