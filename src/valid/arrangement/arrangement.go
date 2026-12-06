package arrangement

func validArrangement(pairs [][]int) [][]int {
	n := len(pairs) + 1
	g := make(map[int][]int, n)
	inSet := make(map[int]int, n)
	for _, pair := range pairs {
		if vs, ok := g[pair[0]]; ok {
			g[pair[0]] = append(vs, pair[1])
		} else {
			g[pair[0]] = []int{pair[1]}
		}
		if c, ok := inSet[pair[1]]; ok {
			inSet[pair[1]] = c + 1
		} else {
			inSet[pair[1]] = 1
		}
	}

	start := pairs[0][0]
	// pair 是 edge，但是算法要求的是从节点出发
	for node, indices := range g {
		c, ok := inSet[node]
		if !ok {
			start = node
			break
		}
		// 因为要求每条边都要使用，所以当入度少出度一次，则表示存在有一次是不从任何节点到达该节点的
		// 换句话说它是起点
		if len(indices) == c+1 {
			start = node
			break
		}
	}
	stack := make([]int, 0, n)
	stack = append(stack, start)
	path := make([]int, 0, n)
	// Hierholzer 算法（Hierholzer's Algorithm） 是一种用于寻找图中 欧拉回路（Eulerian Circuit）或欧拉路径（Eulerian Path） 的算法
	for len(stack) > 0 {
		u := stack[len(stack)-1]
		if vs, ok := g[u]; ok && len(vs) > 0 {
			stack = append(stack, vs[len(vs)-1])
			g[u] = vs[:len(vs)-1]
			// 因为中间节点，入度等于出度，终点入度等于出度加1
			// 如果不能连接下一个则可以把它放到路径里，这个时候它已经不能再从这里出发了
			// 如果还能出发，则表示它可以走别的路再重新绕回来，走回原来的路径
		} else {
			path = append(path, u)
			stack = stack[:len(stack)-1]
		}
	}
	out := make([][]int, len(path)-1)
	for i := len(path) - 1; i > 0; i-- {
		out[len(path)-1-i] = []int{path[i], path[i-1]}
	}
	return out
}
