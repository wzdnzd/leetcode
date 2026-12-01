/*
 * @lc app=leetcode.cn id=1202 lang=golang
 *
 * [1202] 交换字符串中的元素
 *
 * https://leetcode.cn/problems/smallest-string-with-swaps/description/
 *
 * algorithms
 * Medium (53.43%)
 * Likes:    362
 * Dislikes: 0
 * Total Accepted:    38.8K
 * Total Submissions: 72K
 * Testcase Example:  '"dcab"\n[[0,3],[1,2]]'
 *
 * 给你一个字符串 s，以及该字符串中的一些「索引对」数组 pairs，其中 pairs[i] = [a, b] 表示字符串中的两个索引（编号从 0
 * 开始）。
 *
 * 你可以 任意多次交换 在 pairs 中任意一对索引处的字符。
 *
 * 返回在经过若干次交换后，s 可以变成的按字典序最小的字符串。
 *
 *
 *
 * 示例 1:
 *
 * 输入：s = "dcab", pairs = [[0,3],[1,2]]
 * 输出："bacd"
 * 解释：
 * 交换 s[0] 和 s[3], s = "bcad"
 * 交换 s[1] 和 s[2], s = "bacd"
 *
 *
 * 示例 2：
 *
 * 输入：s = "dcab", pairs = [[0,3],[1,2],[0,2]]
 * 输出："abcd"
 * 解释：
 * 交换 s[0] 和 s[3], s = "bcad"
 * 交换 s[0] 和 s[2], s = "acbd"
 * 交换 s[1] 和 s[2], s = "abcd"
 *
 * 示例 3：
 *
 * 输入：s = "cba", pairs = [[0,1],[1,2]]
 * 输出："abc"
 * 解释：
 * 交换 s[0] 和 s[1], s = "bca"
 * 交换 s[1] 和 s[2], s = "bac"
 * 交换 s[0] 和 s[1], s = "abc"
 *
 *
 *
 *
 * 提示：
 *
 *
 * 1 <= s.length <= 10^5
 * 0 <= pairs.length <= 10^5
 * 0 <= pairs[i][0], pairs[i][1] < s.length
 * s 中只含有小写英文字母
 *
 *
 */

// @lc code=start
package main

import "slices"

func smallestStringWithSwaps(s string, pairs [][]int) string {
	n := len(s)

	fa := make([]int, n)
	for i := range fa {
		fa[i] = i
	}

	var find func(int) int
	find = func(x int) int {
		if fa[x] != x {
			fa[x] = find(fa[x])
		}

		return fa[x]
	}

	for _, pair := range pairs {
		fa[find(pair[0])] = find(pair[1])
	}

	indexGroups := make([][]int, n)
	for i := range n {
		index := find(i)
		indexGroups[index] = append(indexGroups[index], i)
	}

	chars := make([]byte, n)
	for _, index := range indexGroups {
		t := make([]byte, len(index))
		for i, j := range index {
			t[i] = s[j]
		}
		slices.Sort(t)

		for i, c := range t {
			chars[index[i]] = c
		}
	}

	return string(chars)
}

// @lc code=end
