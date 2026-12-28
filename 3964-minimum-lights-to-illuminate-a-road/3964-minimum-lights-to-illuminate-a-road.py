class Solution:
    def minLights(self, lights: list[int]) -> int:
        n = len(lights)

        diff = [0] * (n + 1)
        for i, v in enumerate(lights):
            if v:
                diff[max(0, i - v)] += 1
                diff[min(n, i + v + 1)] -= 1
        
        pre = [0] * (n + 1)
        for i in range(n):
            pre[i + 1] = pre[i] + diff[i]
        
        count = 0
        add = 0
        for i in range(1, len(pre)):
            if add and pre[i]: # add > 0 and pre[i] != 0
                count += 1
                add = 0
            elif add == 3 and not pre[i]:
                count += 1
                add = 1
            elif not pre[i]:
                add += 1
        
        if add:
            count += 1

        return count

# array, diff arr, prefix sum
# time: O(n)
# space: O(n)