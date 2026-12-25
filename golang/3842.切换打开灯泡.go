/*
 * @lc app=leetcode.cn id=3842 lang=golang
 *
 * [3842] 切换打开灯泡
 *
 * https://leetcode.cn/problems/toggle-light-bulbs/description/
 *
 * algorithms
 * Easy (80.37%)
 * Likes:    2
 * Dislikes: 0
 * Total Accepted:    3.2K
 * Total Submissions: 3.9K
 * Testcase Example:  '[10,30,20,10]'
 *
 * 给你一个整数数组 bulbs，其中每个元素的取值范围为 1 到 100。
 *
 * 有 100 个电灯泡，按从 1 到 100 编号，初始时所有灯泡均为关闭状态。
 *
 * 对于数组 bulbs 中的每一个元素 bulbs[i]，执行以下操作：
 *
 *
 * 如果第 bulbs[i] 个灯泡当前是关闭状态，将其打开。
 * 如果第 bulbs[i] 个灯泡当前是打开状态，将其关闭。
 *
 *
 * 返回一个整数列表，表示最终处于打开状态的灯泡编号，按升序排列。如果没有灯泡是打开的，返回一个空列表。
 *
 *
 *
 * 示例 1：
 *
 *
 * 输入： bulbs = [10,30,20,10]
 *
 * 输出： [20,30]
 *
 * 解释：
 *
 *
 * 第 bulbs[0] = 10 个灯泡当前是关闭状态，将其打开。
 * 第 bulbs[1] = 30 个灯泡当前是关闭状态，将其打开。
 * 第 bulbs[2] = 20 个灯泡当前是关闭状态，将其打开。
 * 第 bulbs[3] = 10 个灯泡当前是打开状态，将其关闭。
 * 最终，第 20 个和第 30 个灯泡处于打开状态。
 *
 *
 *
 * 示例 2：
 *
 *
 * 输入： bulbs = [100,100]
 *
 * 输出： []
 *
 * 解释：
 *
 *
 * 第 bulbs[0] = 100 个灯泡当前是关闭状态，将其打开。
 * 第 bulbs[1] = 100 个灯泡当前是打开状态，将其关闭。
 * 最终，没有灯泡处于打开状态。
 *
 *
 *
 *
 *
 * 提示：
 *
 *
 * 1 <= bulbs.length <= 100
 * 1 <= bulbs[i] <= 100
 *
 *
 */

// @lc code=start
package main

import "slices"

func toggleLightBulbs(bulbs []int) []int {
	records := map[int]int{}
	for _, i := range bulbs {
		records[i] ^= 1
	}

	result := make([]int, 0)
	for i, recird := range records {
		if recird > 0 {
			result = append(result, i)
		}
	}

	slices.Sort(result)
	return result
}

// @lc code=end
