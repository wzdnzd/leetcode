/*
 * @lc app=leetcode.cn id=2060 lang=java
 *
 * [2060] 同源字符串检测
 *
 * https://leetcode.cn/problems/check-if-an-original-string-exists-given-two-encoded-strings/description/
 *
 * algorithms
 * Hard (42.12%)
 * Likes:    43
 * Dislikes: 0
 * Total Accepted:    3K
 * Total Submissions: 6.3K
 * Testcase Example:  '"internationalization"\n"i18n"'
 *
 * 原字符串由小写字母组成，可以按下述步骤编码：
 * 
 * 
 * 任意将其 分割 为由若干 非空 子字符串组成的一个 序列 。
 * 任意选择序列中的一些元素（也可能不选择），然后将这些元素替换为元素各自的长度（作为一个数字型的字符串）。
 * 重新 顺次连接 序列，得到编码后的字符串。
 * 
 * 
 * 例如，编码 "abcdefghijklmnop" 的一种方法可以描述为：
 * 
 * 
 * 将原字符串分割得到一个序列：["ab", "cdefghijklmn", "o", "p"] 。
 * 选出其中第二个和第三个元素并分别替换为它们自身的长度。序列变为 ["ab", "12", "1", "p"] 。
 * 重新顺次连接序列中的元素，得到编码后的字符串："ab121p" 。
 * 
 * 
 * 给你两个编码后的字符串 s1 和 s2 ，由小写英文字母和数字 1-9 组成。如果存在能够同时编码得到 s1 和 s2 原字符串，返回 true
 * ；否则，返回 false。
 * 
 * 注意：生成的测试用例满足 s1 和 s2 中连续数字数不超过 3 。
 * 
 * 
 * 
 * 示例 1：
 * 
 * 输入：s1 = "internationalization", s2 = "i18n"
 * 输出：true
 * 解释："internationalization" 可以作为原字符串
 * - "internationalization" 
 * ⁠ -> 分割：      ["internationalization"]
 * ⁠ -> 不替换任何元素
 * ⁠ -> 连接：      "internationalization"，得到 s1
 * - "internationalization"
 * ⁠ -> 分割：      ["i", "nternationalizatio", "n"]
 * ⁠ -> 替换：      ["i", "18",                 "n"]
 * ⁠ -> 连接：      "i18n"，得到 s2
 * 
 * 
 * 示例 2：
 * 
 * 输入：s1 = "l123e", s2 = "44"
 * 输出：true
 * 解释："leetcode" 可以作为原字符串
 * - "leetcode" 
 * ⁠ -> 分割：       ["l", "e", "et", "cod", "e"]
 * ⁠ -> 替换：       ["l", "1", "2",  "3",   "e"]
 * ⁠ -> 连接：       "l123e"，得到 s1
 * - "leetcode" 
 * ⁠ -> 分割：       ["leet", "code"]
 * ⁠ -> 替换：       ["4",    "4"]
 * ⁠ -> 连接：       "44"，得到 s2
 * 
 * 
 * 示例 3：
 * 
 * 输入：s1 = "a5b", s2 = "c5b"
 * 输出：false
 * 解释：不存在这样的原字符串
 * - 编码为 s1 的字符串必须以字母 'a' 开头
 * - 编码为 s2 的字符串必须以字母 'c' 开头
 * 
 * 
 * 示例 4：
 * 
 * 输入：s1 = "112s", s2 = "g841"
 * 输出：true
 * 解释："gaaaaaaaaaaaas" 可以作为原字符串
 * - "gaaaaaaaaaaaas"
 * ⁠ -> 分割：       ["g", "aaaaaaaaaaaa", "s"]
 * ⁠ -> 替换：       ["1", "12",           "s"]
 * ⁠ -> 连接：       "112s"，得到 s1
 * - "gaaaaaaaaaaaas"
 * ⁠ -> 分割：       ["g", "aaaaaaaa", "aaaa", "s"]
 * ⁠ -> 替换：       ["g", "8",        "4",    "1"]
 * ⁠ -> 连接         "g841"，得到 s2
 * 
 * 
 * 示例 5：
 * 
 * 输入：s1 = "ab", s2 = "a2"
 * 输出：false
 * 解释：不存在这样的原字符串
 * - 编码为 s1 的字符串由两个字母组成
 * - 编码为 s2 的字符串由三个字母组成
 * 
 * 
 * 
 * 
 * 提示：
 * 
 * 
 * 1 <= s1.length, s2.length <= 40
 * s1 和 s2 仅由数字 1-9 和小写英文字母组成
 * s1 和 s2 中连续数字数不超过 3
 * 
 * 
 */

// @lc code=start

import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;

class Solution {

    public boolean possiblyEquals(String s1, String s2) {
        int m = s1.length(), n = s2.length();
        List<List<Set<Integer>>> dp = new ArrayList<>();

        for (int i = 0; i <= m; i++) {
            List<Set<Integer>> row = new ArrayList<>();
            for (int j = 0; j <= n; j++)
                row.add(new HashSet<>());

            dp.add(row);
        }

        dp.get(0).get(0).add(0);

        for (int i = 0; i <= m; i++) {
            for (int j = 0; j <= n; j++) {
                for (int k = i - 1, unit = 1, num = 0; k >= 0 && Character.isDigit(s1.charAt(k)); k--, unit *= 10) {

                    int digit = s1.charAt(k) - '0';
                    num += digit * unit;

                    for (int prevDiff : dp.get(k).get(j))
                        dp.get(i).get(j).add(prevDiff + num);
                }

                for (int k = j - 1, unit = 1, num = 0; k >= 0 && Character.isDigit(s2.charAt(k)); k--, unit *= 10) {
                    int digit = s2.charAt(k) - '0';
                    num += digit * unit;

                    for (int prevDiff : dp.get(i).get(k))
                        dp.get(i).get(j).add(prevDiff - num);
                }

                if (i > 0 && Character.isLetter(s1.charAt(i - 1))) {
                    for (int prevDiff : dp.get(i - 1).get(j)) {
                        if (prevDiff < 0)
                            dp.get(i).get(j).add(prevDiff + 1);
                    }
                }

                if (j > 0 && Character.isLetter(s2.charAt(j - 1))) {
                    for (int prevDiff : dp.get(i).get(j - 1)) {
                        if (prevDiff > 0)
                            dp.get(i).get(j).add(prevDiff - 1);
                    }
                }

                if (i > 0 && j > 0
                        && s1.charAt(i - 1) == s2.charAt(j - 1)
                        && dp.get(i - 1).get(j - 1).contains(0))
                    dp.get(i).get(j).add(0);
            }
        }

        return dp.get(m).get(n).contains(0);
    }
}
// @lc code=end
