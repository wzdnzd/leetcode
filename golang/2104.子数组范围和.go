/*
 * @lc app=leetcode.cn id=2104 lang=golang
 *
 * [2104] 子数组范围和
 *
 * https://leetcode.cn/problems/sum-of-subarray-ranges/description/
 *
 * algorithms
 * Medium (63.96%)
 * Likes:    351
 * Dislikes: 0
 * Total Accepted:    49.6K
 * Total Submissions: 77.1K
 * Testcase Example:  '[1,2,3]'
 *
 * 给你一个整数数组 nums 。nums 中，子数组的 范围 是子数组中最大元素和最小元素的差值。
 *
 * 返回 nums 中 所有 子数组范围的 和 。
 *
 * 子数组是数组中一个连续 非空 的元素序列。
 *
 *
 *
 * 示例 1：
 *
 *
 * 输入：nums = [1,2,3]
 * 输出：4
 * 解释：nums 的 6 个子数组如下所示：
 * [1]，范围 = 最大 - 最小 = 1 - 1 = 0
 * [2]，范围 = 2 - 2 = 0
 * [3]，范围 = 3 - 3 = 0
 * [1,2]，范围 = 2 - 1 = 1
 * [2,3]，范围 = 3 - 2 = 1
 * [1,2,3]，范围 = 3 - 1 = 2
 * 所有范围的和是 0 + 0 + 0 + 1 + 1 + 2 = 4
 *
 * 示例 2：
 *
 *
 * 输入：nums = [1,3,3]
 * 输出：4
 * 解释：nums 的 6 个子数组如下所示：
 * [1]，范围 = 最大 - 最小 = 1 - 1 = 0
 * [3]，范围 = 3 - 3 = 0
 * [3]，范围 = 3 - 3 = 0
 * [1,3]，范围 = 3 - 1 = 2
 * [3,3]，范围 = 3 - 3 = 0
 * [1,3,3]，范围 = 3 - 1 = 2
 * 所有范围的和是 0 + 0 + 0 + 2 + 0 + 2 = 4
 *
 *
 * 示例 3：
 *
 *
 * 输入：nums = [4,-2,-3,4,1]
 * 输出：59
 * 解释：nums 中所有子数组范围的和是 59
 *
 *
 *
 *
 * 提示：
 *
 *
 * 1 <= nums.length <= 1000
 * -10^9 <= nums[i] <= 10^9
 *
 *
 *
 *
 * 进阶：你可以设计一种时间复杂度为 O(n) 的解决方案吗？
 *
 */

// @lc code=start
package main

func subArrayRanges(nums []int) int64 {
	maxSum := sumSubarrayExtremum(nums, true)
	minSum := sumSubarrayExtremum(nums, false)

	return maxSum - minSum
}

func sumSubarrayExtremum(nums []int, isMaximum bool) int64 {
	n := len(nums)

	left := make([]int, n)
	right := make([]int, n)

	for i := range right {
		right[i] = n
	}

	stack := make([]int, 0, n)

	for i, current := range nums {
		for len(stack) > 0 {
			topIndex := stack[len(stack)-1]
			topValue := nums[topIndex]

			shouldPop := topValue <= current
			if !isMaximum {
				shouldPop = topValue >= current
			}

			if !shouldPop {
				break
			}

			right[topIndex] = i
			stack = stack[:len(stack)-1]
		}

		left[i] = -1
		if len(stack) > 0 {
			left[i] = stack[len(stack)-1]
		}

		stack = append(stack, i)
	}

	var sum int64
	for i, num := range nums {
		leftCount := int64(i - left[i])
		rightCount := int64(right[i] - i)

		sum += leftCount * rightCount * int64(num)
	}

	return sum
}

// @lc code=end
