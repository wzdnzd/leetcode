/*
 * @lc app=leetcode.cn id=2295 lang=golang
 *
 * [2295] 替换数组中的元素
 *
 * https://leetcode.cn/problems/replace-elements-in-an-array/description/
 *
 * algorithms
 * Medium (59.19%)
 * Likes:    26
 * Dislikes: 0
 * Total Accepted:    12K
 * Total Submissions: 19.7K
 * Testcase Example:  '[1,2,4,6]\n[[1,3],[4,7],[6,1]]'
 *
 * 给你一个下标从 0 开始的数组 nums ，它包含 n 个 互不相同 的正整数。请你对这个数组执行 m 个操作，在第 i 个操作中，你需要将数字
 * operations[i][0] 替换成 operations[i][1] 。
 *
 * 题目保证在第 i 个操作中：
 *
 *
 * operations[i][0] 在 nums 中存在。
 * operations[i][1] 在 nums 中不存在。
 *
 *
 * 请你返回执行完所有操作后的数组。
 *
 *
 *
 * 示例 1：
 *
 * 输入：nums = [1,2,4,6], operations = [[1,3],[4,7],[6,1]]
 * 输出：[3,2,7,1]
 * 解释：我们对 nums 执行以下操作：
 * - 将数字 1 替换为 3 。nums 变为 [3,2,4,6] 。
 * - 将数字 4 替换为 7 。nums 变为 [3,2,7,6] 。
 * - 将数字 6 替换为 1 。nums 变为 [3,2,7,1] 。
 * 返回最终数组 [3,2,7,1] 。
 *
 *
 * 示例 2：
 *
 * 输入：nums = [1,2], operations = [[1,3],[2,1],[3,2]]
 * 输出：[2,1]
 * 解释：我们对 nums 执行以下操作：
 * - 将数字 1 替换为 3 。nums 变为 [3,2] 。
 * - 将数字 2 替换为 1 。nums 变为 [3,1] 。
 * - 将数字 3 替换为 2 。nums 变为 [2,1] 。
 * 返回最终数组 [2,1] 。
 *
 *
 *
 *
 * 提示：
 *
 *
 * n == nums.length
 * m == operations.length
 * 1 <= n, m <= 10^5
 * nums 中所有数字 互不相同 。
 * operations[i].length == 2
 * 1 <= nums[i], operations[i][0], operations[i][1] <= 10^6
 * 在执行第 i 个操作时，operations[i][0] 在 nums 中存在。
 * 在执行第 i 个操作时，operations[i][1] 在 nums 中不存在。
 *
 *
 */

// @lc code=start
package main

func arrayChange(nums []int, operations [][]int) []int {
	records := make(map[int]int, len(nums))
	for i, num := range nums {
		records[num] = i
	}

	for _, operation := range operations {
		old, new := operation[0], operation[1]
		index := records[old]
		delete(records, old)
		nums[index] = new
		records[new] = index
	}

	return nums
}

// @lc code=end
