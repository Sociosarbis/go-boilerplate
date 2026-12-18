package cost10

func minimumCost(nums []int, cost []int, k int) int64 {
	n := len(nums)
	dp := make([]int64, n)
	prefix := make([]int, 1+n)
	prefixCost := make([]int, 1+n)
	for i, num := range nums {
		prefix[i+1] = prefix[i] + num
		prefixCost[i+1] = prefixCost[i] + cost[i]
	}
	for i := n - 1; i >= 0; i-- {
		dp[i] = int64(prefix[n]+k) * int64(prefixCost[n]-prefixCost[i])
		for j := i + 1; j < n; j++ {
			temp := int64(prefix[j]+k)*int64(prefixCost[j]-prefixCost[i]) + int64(k)*int64(prefixCost[n]-prefixCost[j]) + dp[j]
			if temp < dp[i] {
				dp[i] = temp
			}
		}
	}
	return dp[0]
}
