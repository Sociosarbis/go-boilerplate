package bulbs

func toggleLightBulbs(bulbs []int) []int {
	out := make([]int, 0, len(bulbs))
	state := [101]bool{}
	for _, bulb := range bulbs {
		state[bulb] = !state[bulb]
	}
	for i := 1; i <= 100; i++ {
		if state[i] {
			out = append(out, i)
		}
	}
	return out
}
