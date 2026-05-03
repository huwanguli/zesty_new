package runner

// findCycle 在有向图中查找一个环，返回环路径
// graph: node -> needs
func findCycle(graph map[string][]string) []string {
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)

	state := map[string]int{}
	parent := map[string]string{}

	var cycle []string
	var dfs func(string) bool
	dfs = func(u string) bool {
		state[u] = visiting
		for _, v := range graph[u] {
			if state[v] == unvisited {
				parent[v] = u
				if dfs(v) {
					return true
				}
			} else if state[v] == visiting {
				// 找到回边 u -> v, 构造环
				path := []string{v}
				cur := u
				for cur != v {
					path = append(path, cur)
					cur = parent[cur]
				}
				path = append(path, v) //闭环
				// 反转成可读顺序
				for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
					path[i], path[j] = path[j], path[i]
				}
				cycle = path
				return true
			}
		}
		state[u] = visited
		return false
	}

	for node := range graph {
		if state[node] == unvisited {
			if dfs(node) {
				return cycle
			}
		}
	}
	return nil
}

// joinCycle 将环的路径打印出来
func joinCycle(cycle []string) string {
	if len(cycle) == 0 {
		return ""
	}
	out := cycle[0]
	for i := 1; i < len(cycle); i++ {
		out += " -> " + cycle[i]
	}
	return out
}
