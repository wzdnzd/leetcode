/*
 * @lc app=leetcode.cn id=414 lang=golang
 * @lc slug=third-maximum-number
 *
 * [414] 第三大的数
 * https://leetcode.cn/problems/third-maximum-number/description/
 * 简单 (41.6%)
 *
 * 给定一个整数数组 `nums`。
 *
 * 返回此数组中 **第三大的数** 。如果不存在，则返回数组中 **最大** 的数。
 *
 * **示例 1：**
 *
 * ```text
 * 输入：[3, 2, 1]
 * 输出：1
 * 解释：第三大的数是 1 。
 * ```
 *
 * **示例 2：**
 *
 * ```text
 * 输入：[1, 2]
 * 输出：2
 * 解释：第三大的数不存在, 所以返回最大的数 2 。
 * ```
 *
 * **示例 3：**
 *
 * ```text
 * 输入：[2, 2, 3, 1]
 * 输出：1
 * 解释：注意，要求返回第三大的数，是指在所有不同数字中排第三大的数。
 * 此例中存在两个值为 2 的数，它们都排第二。在所有不同数字中排第三大的数为 1 。
 * ```
 *
 * **提示：**
 *
 * - `1 <= nums.length <= 10^4`
 *
 * - `-2^31 <= nums[i] <= 2^31 - 1`
 *
 * **进阶：** 你能设计一个时间复杂度 `O(n)` 的解决方案吗？
 */

package main

import "math"

// @lc code=start
func thirdMax(nums []int) int {
	first, second, third := math.MinInt, math.MinInt, math.MinInt

	for _, num := range nums {
		if num > first {
			first, second, third = num, first, second
		} else if first > num && num > second {
			second, third = num, second
		} else if second > num && num > third {
			third = num
		}
	}

	if third == math.MinInt {
		return first
	}

	return third
}

// @lc code=end
