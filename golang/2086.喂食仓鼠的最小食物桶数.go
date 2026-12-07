/*
 * @lc app=leetcode.cn id=2086 lang=golang
 *
 * [2086] 喂食仓鼠的最小食物桶数
 *
 * https://leetcode.cn/problems/minimum-number-of-food-buckets-to-feed-the-hamsters/description/
 *
 * algorithms
 * Medium (49.86%)
 * Likes:    52
 * Dislikes: 0
 * Total Accepted:    10.5K
 * Total Submissions: 20.4K
 * Testcase Example:  '"H..H"'
 *
 * 给你一个下标从 0 开始的字符串 hamsters ，其中 hamsters[i]  要么是：
 *
 *
 * 'H' 表示有一个仓鼠在下标 i ，或者
 * '.' 表示下标 i 是空的。
 *
 *
 * 你将要在空的位置上添加一定数量的食物桶来喂养仓鼠。如果仓鼠的左边或右边至少有一个食物桶，就可以喂食它。更正式地说，如果你在位置 i - 1 或者 i +
 * 1 放置一个食物桶，就可以喂养位置为 i 处的仓鼠。
 *
 * 在 空的位置 放置食物桶以喂养所有仓鼠的前提下，请你返回需要的 最少 食物桶数。如果无解请返回 -1 。
 *
 *
 *
 * 示例 1：
 *
 *
 *
 *
 * 输入：hamsters = "H..H"
 * 输出：2
 * 解释：
 * 我们可以在下标为 1 和 2 处放食物桶。
 * 可以发现如果我们只放置 1 个食物桶，其中一只仓鼠将得不到喂养。
 *
 *
 * 示例 2：
 *
 *
 *
 *
 * 输入：street = ".H.H."
 * 输出：1
 * 解释：
 * 我们可以在下标为 2 处放置一个食物桶。
 *
 *
 * 示例 3：
 *
 *
 * 输入：street = ".HHH."
 * 输出：-1
 * 解释：
 * 如果我们如图那样在每个空位放置食物桶，下标 2 处的仓鼠将吃不到食物。
 *
 *
 *
 *
 * 提示：
 *
 *
 * 1 <= hamsters.length <= 10^5
 * hamsters[i] 要么是 'H' ，要么是 '.' 。
 *
 *
 */

// @lc code=start
package main

func minimumBuckets(hamsters string) int {
	count, last := 0, -2
	for i, c := range hamsters {
		if c == '.' {
			continue
		}

		if last == i-1 {
		} else if i < len(hamsters)-1 && hamsters[i+1] == '.' {
			last = i + 1
			count++
		} else if i > 0 && hamsters[i-1] == '.' {
			count++
		} else {
			return -1
		}
	}

	return count
}

// @lc code=end
