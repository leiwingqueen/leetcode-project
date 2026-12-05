package array

import "sort"

// 给你一个字符串 s，以及该字符串中的一些「索引对」数组 pairs，其中 pairs[i] = [a, b] 表示字符串中的两个索引（编号从 0 开始）。
//
//你可以 任意多次交换 在 pairs 中任意一对索引处的字符。
//
//返回在经过若干次交换后，s 可以变成的按字典序最小的字符串。
//
//
//
//示例 1:
//
//输入：s = "dcab", pairs = [[0,3],[1,2]]
//输出："bacd"
//解释：
//交换 s[0] 和 s[3], s = "bcad"
//交换 s[1] 和 s[2], s = "bacd"
//示例 2：
//
//输入：s = "dcab", pairs = [[0,3],[1,2],[0,2]]
//输出："abcd"
//解释：
//交换 s[0] 和 s[3], s = "bcad"
//交换 s[0] 和 s[2], s = "acbd"
//交换 s[1] 和 s[2], s = "abcd"
//示例 3：
//
//输入：s = "cba", pairs = [[0,1],[1,2]]
//输出："abc"
//解释：
//交换 s[0] 和 s[1], s = "bca"
//交换 s[1] 和 s[2], s = "bac"
//交换 s[0] 和 s[1], s = "abc"
//
//
//提示：
//
//1 <= s.length <= 10^5
//0 <= pairs.length <= 10^5
//0 <= pairs[i][0], pairs[i][1] < s.length
//s 中只含有小写英文字母

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)
	graph := make([][]int, n)
	for _, pair := range pairs {
		x, y := pair[0], pair[1]
		graph[x] = append(graph[x], y)
		graph[y] = append(graph[y], x)
	}
	// 尝试用bfs给能够替换的节点染上相同的颜色
	bfs := func(node int, visit []bool) []int {
		if visit[node] {
			return nil
		}
		visit[node] = true
		c := []int{node}
		var queue []int
		queue = append(queue, node)
		for len(queue) > 0 {
			size := len(queue)
			for _, cur := range queue[:size] {
				for _, next := range graph[cur] {
					if !visit[next] {
						visit[next] = true
						c = append(c, next)
						queue = append(queue, next)
					}
				}
			}
			queue = queue[size:]
		}
		return c
	}
	visit := make([]bool, n)
	res := make([]byte, n)
	for i := 0; i < n; i++ {
		if !visit[i] {
			idx := bfs(i, visit)
			sort.Ints(idx)
			values := make([]byte, len(idx))
			for j := range idx {
				values[j] = s[idx[j]]
			}
			sort.Slice(values, func(j, k int) bool {
				return values[j] < values[k]
			})
			for j, k := range idx {
				res[k] = values[j]
			}
		}
	}
	return string(res)

}
