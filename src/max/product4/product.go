package product4

func abs(num int) int {
	if num < 0 {
		return -num
	}
	return num
}

func maxProduct(nums []int) int64 {
	var a, b int
	for _, num := range nums {
		if abs(num) >= a {
			a, b = abs(num), a
		} else if abs(num) > b {
			b = abs(num)
		}
	}
	return int64(a) * int64(b) * 1e5
}
