package lights

func divide(v int) int {
	if v%3 == 0 {
		return v / 3
	}
	return v/3 + 1
}

func minLights(lights []int) int {
	var min int
	start, end := -1, -1
	stack := [][2]int{}
	for i, v := range lights {
		if v == 0 {
			if i >= min {
				if start == -1 {
					start = i
				}
				end = i
			}
			continue
		}
		if start != -1 {
			stack = append(stack, [2]int{start, end})
			start, end = -1, -1
		}
		j := len(stack) - 1
		for ; j >= 0; j-- {
			if stack[j][0] >= i-v {
				continue
			}
			if stack[j][1] >= i-v {
				stack[j][1] = i - v - 1
			}
			break
		}
		stack = stack[:j+1]
		if i+v+1 > min {
			min = i + v + 1
		}
	}
	var out int
	for _, item := range stack {
		out += divide(item[1] - item[0] + 1)
	}
	if start >= 0 {
		return out + divide(end-start+1)
	}
	return out
}
