/*
 * @lc app=leetcode.cn id=1796 lang=golang
 * @lc slug=second-largest-digit-in-a-string
 *
 * [1796] 字符串中第二大的数字
 * https://leetcode.cn/problems/second-largest-digit-in-a-string/description/
 * 简单 (55.4%)
 *
 * 给你一个混合字符串 `s` ，请你返回 `s` 中 **第二大** 的数字，如果不存在第二大的数字，请你返回 `-1` 。
 *
 * **混合字符串** 由小写英文字母和数字组成。
 *
 * **示例 1：**
 *
 * ```text
 * 输入：s = "dfa12321afd"
 * 输出：2
 * 解释：出现在 s 中的数字包括 [1, 2, 3] 。第二大的数字是 2 。
 * ```
 *
 * **示例 2：**
 *
 * ```text
 * 输入：s = "abc1111"
 * 输出：-1
 * 解释：出现在 s 中的数字只包含 [1] 。没有第二大的数字。
 * ```
 *
 * **提示：**
 *
 * - `1 <= s.length <= 500`
 *
 * - `s` 只包含小写英文字母和（或）数字。
 */

package main

// @lc code=start
func secondHighest(s string) int {
	first, second := -1, -1

	for _, c := range s {
		gap := int(c - '0')
		if gap >= 0 && gap <= 9 {
			if gap > first {
				second = first
				first = gap
			} else if second < gap && gap < first {
				second = gap
			}
		}
	}

	return second
}

// @lc code=end
