/*
 * @lc app=leetcode.cn id=2097 lang=golang
 *
 * [2097] 合法重新排列数对
 *
 * https://leetcode.cn/problems/valid-arrangement-of-pairs/description/
 *
 * algorithms
 * Hard (42.04%)
 * Likes:    64
 * Dislikes: 0
 * Total Accepted:    5.4K
 * Total Submissions: 12.2K
 * Testcase Example:  '[[5,1],[4,5],[11,9],[9,4]]'
 *
 * 给你一个下标从 0 开始的二维整数数组 pairs ，其中 pairs[i] = [starti, endi] 。如果 pairs
 * 的一个重新排列，满足对每一个下标 i （ 1 <= i < pairs.length ）都有 endi-1 == starti
 * ，那么我们就认为这个重新排列是 pairs 的一个 合法重新排列 。
 *
 * 请你返回 任意一个 pairs 的合法重新排列。
 *
 * 注意：数据保证至少存在一个 pairs 的合法重新排列。
 *
 *
 *
 * 示例 1：
 *
 *
 * 输入：pairs = [[5,1],[4,5],[11,9],[9,4]]
 * 输出：[[11,9],[9,4],[4,5],[5,1]]
 * 解释：
 * 输出的是一个合法重新排列，因为每一个 endi-1 都等于 starti 。
 * end0 = 9 == 9 = start1
 * end1 = 4 == 4 = start2
 * end2 = 5 == 5 = start3
 *
 *
 * 示例 2：
 *
 *
 * 输入：pairs = [[1,3],[3,2],[2,1]]
 * 输出：[[1,3],[3,2],[2,1]]
 * 解释：
 * 输出的是一个合法重新排列，因为每一个 endi-1 都等于 starti 。
 * end0 = 3 == 3 = start1
 * end1 = 2 == 2 = start2
 * 重新排列后的数组 [[2,1],[1,3],[3,2]] 和 [[3,2],[2,1],[1,3]] 都是合法的。
 *
 *
 * 示例 3：
 *
 *
 * 输入：pairs = [[1,2],[1,3],[2,1]]
 * 输出：[[1,2],[2,1],[1,3]]
 * 解释：
 * 输出的是一个合法重新排列，因为每一个 endi-1 都等于 starti 。
 * end0 = 2 == 2 = start1
 * end1 = 1 == 1 = start2
 *
 *
 *
 *
 * 提示：
 *
 *
 * 1 <= pairs.length <= 10^5
 * pairs[i].length == 2
 * 0 <= starti, endi <= 10^9
 * starti != endi
 * pairs 中不存在一模一样的数对。
 * 至少 存在 一个合法的 pairs 重新排列。
 *
 *
 */

// @lc code=start
package main

import "slices"

func validArrangement(pairs [][]int) [][]int {
	type edge struct{ to, i int }

	graph := map[int][]edge{}
	degree := map[int]int{}

	for i, p := range pairs {
		x, y := p[0], p[1]
		graph[x] = append(graph[x], edge{y, i})
		degree[y]++
	}

	start := 0
	for i, to := range graph {
		if len(to) == degree[i]+1 {
			start = i
			break
		}

		start = i
	}

	result := make([][]int, 0, len(pairs))

	var dfs func(int)
	dfs = func(x int) {
		for len(graph[x]) > 0 {
			e := graph[x][0]
			graph[x] = graph[x][1:]

			dfs(e.to)
			result = append(result, pairs[e.i])
		}
	}

	dfs(start)

	slices.Reverse(result)
	return result
}

// @lc code=end
