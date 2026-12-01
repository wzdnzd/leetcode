/*
 * @lc app=leetcode.cn id=1201 lang=golang
 *
 * [1201] 丑数 III
 *
 * https://leetcode.cn/problems/ugly-number-iii/description/
 *
 * algorithms
 * Medium (30.91%)
 * Likes:    181
 * Dislikes: 0
 * Total Accepted:    19.9K
 * Total Submissions: 63.2K
 * Testcase Example:  '3\n2\n3\n5'
 *
 * 丑数是可以被 a 或 b 或 c 整除的 正整数 。
 *
 * 给你四个整数：n 、a 、b 、c ，请你设计一个算法来找出第 n 个丑数。
 *
 *
 *
 * 示例 1：
 *
 *
 * 输入：n = 3, a = 2, b = 3, c = 5
 * 输出：4
 * 解释：丑数序列为 2, 3, 4, 5, 6, 8, 9, 10... 其中第 3 个是 4。
 *
 * 示例 2：
 *
 *
 * 输入：n = 4, a = 2, b = 3, c = 4
 * 输出：6
 * 解释：丑数序列为 2, 3, 4, 6, 8, 9, 10, 12... 其中第 4 个是 6。
 *
 *
 * 示例 3：
 *
 *
 * 输入：n = 5, a = 2, b = 11, c = 13
 * 输出：10
 * 解释：丑数序列为 2, 4, 6, 8, 10, 11, 12, 13... 其中第 5 个是 10。
 *
 *
 *
 *
 * 提示：
 *
 *
 * 1 <= n, a, b, c <= 10^9
 * 1 <= a * b * c <= 10^18
 * 本题结果在 [1, 2 * 10^9] 的范围内
 *
 *
 */

// @lc code=start
package main

func nthUglyNumber(n, a, b, c int) int {
	lcmAB := lcm(a, b)
	lcmAC := lcm(a, c)
	lcmBC := lcm(b, c)
	lcmABC := lcm(lcmAB, c)

	check := func(x int) bool {
		return x/a+x/b+x/c-x/lcmAB-x/lcmAC-x/lcmBC+x/lcmABC >= n
	}

	left, right := 0, min(min(a, min(b, c))*n, 2e9)
	for left+1 < right {
		mid := left + (right-left)/2
		if check(mid) {
			right = mid
		} else {
			left = mid
		}
	}

	return right
}

func gcd(x, y int) int {
	for x != 0 {
		x, y = y%x, x
	}

	return y
}

func lcm(x, y int) int {
	return x / gcd(x, y) * y
}

func min(x, y int) int {
	if x <= y {
		return x
	}

	return y
}

// @lc code=end
