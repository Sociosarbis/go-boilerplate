package difference

func abs(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

func minimumAverageDifference(nums []int) int {
	n := int64(len(nums))
	if n == 1 {
		return 0
	}
	a := int64(nums[0])
	var sum int64
	for _, num := range nums {
		sum += int64(num)
	}
	min := abs(a - (sum-a)/(n-1))
	var out int
	var i int64 = 1
	for ; i+1 < n; i++ {
		a += int64(nums[i])
		temp := abs((a)/(i+1) - (sum-a)/(n-1-i))
		if temp < min {
			min = temp
			out = int(i)
		}
	}
	if sum/n < min {
		return int(n) - 1
	}
	return out
}
