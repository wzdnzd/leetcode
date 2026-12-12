/*
 * @lc app=leetcode.cn id=3732 lang=golang
 *
 * [3732] 一次替换后的三元素最大乘积
 *
 * https://leetcode.cn/problems/maximum-product-of-three-elements-after-one-replacement/description/
 *
 * algorithms
 * Medium (61.48%)
 * Likes:    7
 * Dislikes: 0
 * Total Accepted:    4.7K
 * Total Submissions: 7.2K
 * Testcase Example:  '[-5,7,0]'
 *
 * 给你一个整数数组 nums。
 *
 *
 * 你 必须 将数组中的 恰好一个 元素替换为范围 [-10^5, 10^5]（包含边界）内的 任意 整数。
 *
 * 在进行这一替换操作后，请确定从修改后的数组中选择 任意三个互不相同的下标 对应的元素所能得到的 最大乘积 。
 *
 * 返回一个整数，表示可以达到的 最大乘积 。
 *
 *
 *
 * 示例 1：
 *
 *
 * 输入： nums = [-5,7,0]
 *
 * 输出： 3500000
 *
 * 解释：
 *
 * 用 -10^5 替换 0，可得数组 [-5, 7, -10^5]，其乘积为 (-5) * 7 * (-10^5) = 3500000。最大乘积为
 * 3500000。
 *
 *
 * 示例 2：
 *
 *
 * 输入： nums = [-4,-2,-1,-3]
 *
 * 输出： 1200000
 *
 * 解释：
 *
 * 有两种方法可以达到最大乘积：
 *
 *
 * [-4, -2, -3] → 将 -2 替换为 10^5 → 乘积为 (-4) * 10^5 * (-3) = 1200000。
 * [-4, -1, -3] → 将 -1 替换为 10^5 → 乘积为 (-4) * 10^5 * (-3) = 1200000。
 *
 * 最大乘积为 1200000。
 *
 * 示例 3：
 *
 *
 * 输入： nums = [0,10,0]
 *
 * 输出： 0
 *
 * 解释：
 *
 * 无论将哪个元素替换为另一个整数，数组始终会包含 0。因此，三个元素的乘积始终为 0，最大乘积为 0。
 *
 *
 *
 *
 * 提示：
 *
 *
 * 3 <= nums.length <= 10^5
 * -10^5 <= nums[i] <= 10^5
 *
 *
 */

// @lc code=start
package main

import "math"

func maxProduct(nums []int) int64 {
	first, second := math.MinInt, math.MinInt

	for _, x := range nums {
		num := abs(x)
		if num >= first {
			second = first
			first = num
		} else if num > second {
			second = num
		}
	}

	return 100000 * int64(first) * int64(second)
}

func abs(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

func max(x, y int) int {
	if x >= y {
		return x
	}

	return y
}

// @lc code=end
