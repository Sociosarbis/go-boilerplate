package change

func arrayChange(nums []int, operations [][]int) []int {
	n := len(nums)
	numToReplacement := make(map[int]int, n)
	replacementToNum := make(map[int]int, n)

	for _, operation := range operations {
		a, b := operation[0], operation[1]
		if c, ok := replacementToNum[a]; ok {
			replacementToNum[b] = c
			delete(replacementToNum, a)
			numToReplacement[c] = b
		} else {
			numToReplacement[a] = b
			replacementToNum[b] = a
		}
	}
	for i, num := range nums {
		if b, ok := numToReplacement[num]; ok {
			nums[i] = b
		}
	}
	return nums
}
