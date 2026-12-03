/*
 * @lc app=leetcode.cn id=1203 lang=java
 *
 * [1203] 项目管理
 *
 * https://leetcode.cn/problems/sort-items-by-groups-respecting-dependencies/description/
 *
 * algorithms
 * Hard (60.20%)
 * Likes:    260
 * Dislikes: 0
 * Total Accepted:    17.9K
 * Total Submissions: 29.3K
 * Testcase Example:  '8\n2\n[-1,-1,1,0,0,1,0,-1]\n[[],[6],[5],[6],[3,6],[],[],[]]'
 *
 * 有 n 个项目，每个项目或者不属于任何小组，或者属于 m 个小组之一。group[i] 表示第 i 个项目所属的小组，如果第 i
 * 个项目不属于任何小组，则 group[i] 等于 -1。项目和小组都是从零开始编号的。可能存在小组不负责任何项目，即没有任何项目属于这个小组。
 * 
 * 请你帮忙按要求安排这些项目的进度，并返回排序后的项目列表：
 * 
 * 
 * 同一小组的项目，排序后在列表中彼此相邻。
 * 项目之间存在一定的依赖关系，我们用一个列表 beforeItems 来表示，其中 beforeItems[i] 表示在进行第 i 个项目前（位于第 i
 * 个项目左侧）应该完成的所有项目。
 * 
 * 
 * 如果存在多个解决方案，只需要返回其中任意一个即可。如果没有合适的解决方案，就请返回一个 空列表 。
 * 
 * 
 * 
 * 示例 1：
 * 
 * 
 * 
 * 
 * 输入：n = 8, m = 2, group = [-1,-1,1,0,0,1,0,-1], beforeItems =
 * [[],[6],[5],[6],[3,6],[],[],[]]
 * 输出：[6,3,4,1,5,2,0,7]
 * 
 * 
 * 示例 2：
 * 
 * 
 * 输入：n = 8, m = 2, group = [-1,-1,1,0,0,1,0,-1], beforeItems =
 * [[],[6],[5],[6],[3],[],[4],[]]
 * 输出：[]
 * 解释：与示例 1 大致相同，但是在排序后的列表中，4 必须放在 6 的前面。
 * 
 * 
 * 
 * 
 * 提示：
 * 
 * 
 * 1 
 * group.length == beforeItems.length == n
 * -1 
 * 0 
 * 0 
 * i != beforeItems[i][j]
 * beforeItems[i] 不含重复元素
 * 
 * 
 */

// @lc code=start

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;
import java.util.Queue;

class Solution {
    public int[] sortItems(int n, int m, int[] group, List<List<Integer>> beforeItems) {
        for (int i = 0; i < n; i++) {
            if (group[i] < 0) {
                group[i] = m;
                m++;
            }
        }

        List<List<Integer>> groupItems = new ArrayList<>(m);
        for (int i = 0; i < m; i++)
            groupItems.add(new ArrayList<>());

        int[] groupIndegrees = new int[m];
        int[] itemIndegrees = new int[n];

        List<List<Integer>> groupNextArr = new ArrayList<>(m);
        for (int i = 0; i < m; i++)
            groupNextArr.add(new ArrayList<>());

        List<List<Integer>> itemNextArr = new ArrayList<>(n);
        for (int i = 0; i < n; i++)
            itemNextArr.add(new ArrayList<>());

        for (int i = 0; i < n; i++) {
            int currGroup = group[i];
            groupItems.get(currGroup).add(i);

            List<Integer> before = beforeItems.get(i);
            for (int j : before) {
                int prevGroup = group[j];
                if (prevGroup == currGroup) {
                    itemIndegrees[i]++;
                    itemNextArr.get(j).add(i);
                } else {
                    groupIndegrees[currGroup]++;
                    groupNextArr.get(prevGroup).add(currGroup);
                }
            }
        }

        List<Integer> groupList = new ArrayList<>();
        for (int i = 0; i < m; i++)
            groupList.add(i);

        int[] groupsOrder = topologicalSort(groupIndegrees, groupNextArr, groupList);
        if (groupsOrder.length != groupList.size())
            return new int[0];

        int[] itemsOrder = new int[n];
        int itemIndex = 0;
        for (int i = 0; i < m; i++) {
            List<Integer> items = groupItems.get(groupsOrder[i]);
            int[] groupItemsOrder = topologicalSort(itemIndegrees, itemNextArr, items);

            int currCount = groupItemsOrder.length;
            if (currCount != items.size())
                return new int[0];

            System.arraycopy(groupItemsOrder, 0, itemsOrder, itemIndex, currCount);
            itemIndex += currCount;
        }

        return itemsOrder;
    }

    private int[] topologicalSort(int[] indegrees, List<List<Integer>> nextArr, List<Integer> nums) {
        int count = nums.size();
        int[] order = new int[count];

        int index = 0;
        Queue<Integer> queue = new ArrayDeque<>();
        for (int num : nums) {
            if (indegrees[num] == 0)
                queue.offer(num);
        }

        while (!queue.isEmpty()) {
            int curr = queue.poll();
            order[index] = curr;
            index++;

            List<Integer> nextList = nextArr.get(curr);
            for (int next : nextList) {
                indegrees[next]--;
                if (indegrees[next] == 0)
                    queue.offer(next);
            }
        }

        return index == count ? order : new int[0];
    }
}
// @lc code=end
