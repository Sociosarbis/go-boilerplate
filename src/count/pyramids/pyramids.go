package pyramids

func countPyramids(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	dp := make([][2]int, n)
	for i := 0; i < n; i++ {
		if grid[m-1][i] != 1 {
			dp[i][0] = -1
		}
	}
	var out int
	for i := m - 2; i >= 0; i-- {
		index := (m - 1 - i) & 1
		preIndex := 1 - index
		if grid[i][n-1] == 0 {
			dp[n-1][index] = -1
		} else {
			dp[n-1][index] = 0
		}
		if grid[i][0] == 0 {
			dp[0][index] = -1
		} else {
			dp[0][index] = 0
		}
		for j := n - 2; j > 0; j-- {
			if grid[i][j] == 0 {
				dp[j][index] = -1
			} else {
				min := m
				for k := -1; k < 2; k++ {
					if dp[j+k][preIndex] < min {
						min = dp[j+k][preIndex]
					}
				}
				dp[j][index] = min + 1
				out += min + 1
			}
		}
	}
	dp = make([][2]int, n)
	for i := 0; i < n; i++ {
		if grid[0][i] != 1 {
			dp[i][0] = -1
		}
	}
	for i := 1; i < m; i++ {
		index := i & 1
		preIndex := 1 - index
		if grid[i][n-1] == 0 {
			dp[n-1][index] = -1
		} else {
			dp[n-1][index] = 0
		}
		if grid[i][0] == 0 {
			dp[0][index] = -1
		} else {
			dp[0][index] = 0
		}
		for j := n - 2; j > 0; j-- {
			if grid[i][j] == 0 {
				dp[j][index] = -1
			} else {
				min := m
				for k := -1; k < 2; k++ {
					if dp[j+k][preIndex] < min {
						min = dp[j+k][preIndex]
					}
				}
				dp[j][index] = min + 1
				out += min + 1
			}
		}
	}
	return out
}
