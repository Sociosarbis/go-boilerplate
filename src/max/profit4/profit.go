package profit

func maxProfit(n int, edges [][]int, score []int) int {
    parent := make([]int, n)
    for _, edge := range edges {
    	parent[edge[1]] |= 1 << edge[0]
    }
    items := []int{0}
    best := map[int]int{0: 0}
    var multiplier int = 1
    for len(items) != 0 {
        m := len(items)
        for i := 0;i < m;i++ {
            mask := items[i]
            profit := best[mask]
            
            var canRelease int
            for j := 0;j < n;j++ {
                if mask & (1 << j) == 0 && mask & parent[j] == parent[j] {
                    canRelease++
                }
            }
            if canRelease + multiplier > n {
                scores := make([]int, 0, canRelease)
                for j := 0;j < n;j++ {
                    if mask & (1 << j) == 0 && mask & parent[j] == parent[j] {
                        scores = append(scores, score[j])
                    }
                }
                sort.Ints(scores)
                nextProfit := profit
                for j := 0;j < canRelease;j++ {
                    nextProfit += scores[j] * (multiplier + j)
                }
                if profit, ok := best[(1 << n) - 1]; !ok || profit < nextProfit {
                    best[(1 << n) - 1] = nextProfit
                }
                continue
            } 
            for j := 0;j < n;j++ {
                if mask & (1 << j) == 0 && mask & parent[j] == parent[j] {
                    nextProfit := profit + score[j] * multiplier
                    nextMask := mask | (1 << j)
                    if profit, ok := best[nextMask]; !ok || profit < nextProfit {
                        items = append(items, nextMask)
                        best[nextMask] = nextProfit
                    }
                }
            }
        }
        items = items[m:]
        multiplier++
    }
    return best[(1 << n) - 1]
}