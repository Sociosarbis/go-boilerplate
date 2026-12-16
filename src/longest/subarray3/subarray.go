package subarray3

func longestSubarray(nums []int) int {
	var l1, r1, l2, r2 int
	n := len(nums)
	for i := 1; i < n; i++ {
		if nums[i] >= nums[i-1] {
			r1 = i
		} else {
			break
		}
	}
	out := r1 - l1 + 1
	if r1+1 < n {
		out++
	}
	l2 = r1 + 1
	r2 = l2
	for i := r2 + 1; i <= n; i++ {
		if i < n && nums[i] >= nums[i-1] {
			r2 = i
		} else {
			if (r1 > l1 && nums[r1-1] <= nums[l2]) || (l2 < r2 && nums[r1] <= nums[l2+1]) {
				if r2-l1+1 >= out {
					out = r2 - l1 + 1
				}
			} else {
				temp := r2 - l2 + 1
				if r2+1 < n || l2 > 0 {
					temp++
				}
				if temp > out {
					out = temp
				}
			}
			l1, r1, l2, r2 = l2, r2, r2+1, r2+1
		}
	}
	return out
}
