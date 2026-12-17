/*
 * @lc app=leetcode.cn id=3872 lang=golang
 *
 * [3872] 替换最多一个元素后的最长等差子数组
 *
 * https://leetcode.cn/problems/longest-arithmetic-sequence-after-changing-at-most-one-element/description/
 *
 * algorithms
 * Medium (26.91%)
 * Likes:    12
 * Dislikes: 0
 * Total Accepted:    2.9K
 * Total Submissions: 8.6K
 * Testcase Example:  '[9,7,5,10,1]'
 *
 * 给你一个整数数组 nums。
 *
 *
 * 如果子数组中相邻元素的差值是一个常数，那么这个子数组被称为 等差子数组。
 *
 * 你可以将 nums 中的 最多 一个元素替换为任意一个 整数。然后，从 nums 中选择一个等差子数组。
 *
 * 返回一个整数，该整数表示你可以选择的 最长 等差子数组的长度。
 *
 * 子数组 是数组中一段连续的元素序列。
 *
 *
 *
 * 示例 1：
 *
 *
 * 输入： nums = [9,7,5,10,1]
 *
 * 输出： 5
 *
 * 解释：
 *
 *
 * 将 nums[3] = 10 替换为 3，数组变为 [9, 7, 5, 3, 1]。
 * 选择子数组 [9, 7, 5, 3, 1]，它是等差数组，相邻元素的公差为 -2。
 *
 *
 *
 * 示例 2：
 *
 *
 * 输入： nums = [1,2,6,7]
 *
 * 输出： 3
 *
 * 解释：
 *
 *
 * 将 nums[0] = 1 替换为 -2，数组变为 [-2, 2, 6, 7]。
 * 选择子数组 [-2, 2, 6, 7]，它是等差数组，相邻元素的公差为 4。
 *
 *
 *
 *
 *
 * 提示：
 *
 *
 * 4 <= nums.length <= 10^5
 * 1 <= nums[i] <= 10^5
 *
 *
 */

// @lc code=start
package main

func longestArithmetic(nums []int) int {
	result, n := 0, len(nums)

	for current := 1; ; {
		start := current - 1
		diff := nums[current] - nums[current-1]

		current++
		for current < n && nums[current]-nums[current-1] == diff {
			current++
		}

		if start >= 2 && nums[start]-nums[start-2] == diff*2 {
			result = max(result, current-start+2)
		} else {
			result = max(result, current-max(start-1, 0))
		}

		if current == n {
			return result
		}

		if current < n-1 && nums[current+1]-nums[current-1] == diff*2 {
			nextIndex := current + 2
			for nextIndex < n && nums[nextIndex]-nums[nextIndex-1] == diff {
				nextIndex++
			}
			result = max(result, nextIndex-start)
		} else {
			result = max(result, current-start+1)
		}
	}
}

func max(x, y int) int {
	if x >= y {
		return x
	}

	return y
}

// @lc code=end
