/*
 * @lc app=leetcode.cn id=3500 lang=golang
 *
 * [3500] 将数组分割为子数组的最小代价
 *
 * https://leetcode.cn/problems/minimum-cost-to-divide-array-into-subarrays/description/
 *
 * algorithms
 * Hard (45.04%)
 * Likes:    13
 * Dislikes: 0
 * Total Accepted:    1.7K
 * Total Submissions: 3.2K
 * Testcase Example:  '[3,1,4]\n[4,6,6]\n1'
 *
 * 给你两个长度相等的整数数组 nums 和 cost，和一个整数 k。
 *
 *
 * 你可以将 nums 分割成多个子数组。第 i 个子数组由元素 nums[l..r] 组成，其代价为：
 *
 *
 * (nums[0] + nums[1] + ... + nums[r] + k * i) * (cost[l] + cost[l + 1] + ... +
 * cost[r])。
 *
 *
 * 注意，i 表示子数组的顺序：第一个子数组为 1，第二个为 2，依此类推。
 *
 * 返回通过任何有效划分得到的 最小 总代价。
 *
 * 子数组 是一个连续的 非空 元素序列。
 *
 *
 *
 * 示例 1：
 *
 *
 * 输入： nums = [3,1,4], cost = [4,6,6], k = 1
 *
 * 输出： 110
 *
 * 解释：
 * 将 nums 分割为子数组 [3, 1] 和 [4] ，得到最小总代价。
 *
 *
 * 第一个子数组 [3,1] 的代价是 (3 + 1 + 1 * 1) * (4 + 6) = 50。
 * 第二个子数组 [4] 的代价是 (3 + 1 + 4 + 1 * 2) * 6 = 60。
 *
 *
 *
 * 示例 2：
 *
 *
 * 输入： nums = [4,8,5,1,14,2,2,12,1], cost = [7,2,8,4,2,2,1,1,2], k = 7
 *
 * 输出： 985
 *
 * 解释：
 * 将 nums 分割为子数组 [4, 8, 5, 1] ，[14, 2, 2] 和 [12, 1] ，得到最小总代价。
 *
 *
 * 第一个子数组 [4, 8, 5, 1] 的代价是 (4 + 8 + 5 + 1 + 7 * 1) * (7 + 2 + 8 + 4) =
 * 525。
 * 第二个子数组 [14, 2, 2] 的代价是 (4 + 8 + 5 + 1 + 14 + 2 + 2 + 7 * 2) * (2 + 2 + 1) =
 * 250。
 * 第三个子数组 [12, 1] 的代价是 (4 + 8 + 5 + 1 + 14 + 2 + 2 + 12 + 1 + 7 * 3) * (1 + 2)
 * = 210。
 *
 *
 *
 *
 *
 * 提示：
 *
 *
 * 1 <= nums.length <= 1000
 * cost.length == nums.length
 * 1 <= nums[i], cost[i] <= 1000
 * 1 <= k <= 1000
 *
 *
 */

// @lc code=start
package main

type vector struct{ x, y int }

func (a vector) sub(b vector) vector { return vector{a.x - b.x, a.y - b.y} }
func (a vector) det(b vector) int    { return a.x*b.y - a.y*b.x }
func (a vector) dot(b vector) int    { return a.x*b.x + a.y*b.y }

func minimumCost(nums, cost []int, k int) int64 {
	totalCost := 0
	for _, x := range cost {
		totalCost += x
	}

	q := []vector{{}}
	sumNum, sumCost := 0, 0

	for i, num := range nums {
		sumNum += num
		sumCost += cost[i]

		p := vector{-sumNum - k, 1}
		for len(q) > 1 && p.dot(q[0]) >= p.dot(q[1]) {
			q = q[1:]
		}

		p = vector{sumCost, p.dot(q[0]) + sumNum*sumCost + k*totalCost}
		for len(q) > 1 && q[len(q)-1].sub(q[len(q)-2]).det(p.sub(q[len(q)-1])) <= 0 {
			q = q[:len(q)-1]
		}

		q = append(q, p)
	}

	return int64(q[len(q)-1].y)
}

// @lc code=end
