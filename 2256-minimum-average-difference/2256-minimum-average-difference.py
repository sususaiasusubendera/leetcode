class Solution:
    def minimumAverageDifference(self, nums: list[int]) -> int:
        n = len(nums)
        pre = [0] * (n + 1)
        for i, num in enumerate(nums):
            pre[i + 1] = pre[i] + num
        
        avg_diff = 9_999_999
        idx = -1
        for i in range(n):
            a = pre[i + 1] // (i + 1)
            b = pre[n] - pre[i + 1]
            if n - i - 1 == 0:
                b = 0
            else:
                b //= n - i - 1
            curr = abs(a - b)

            if curr < avg_diff:
                avg_diff = curr
                idx = i
        
        return idx

# array, prefix sum
# time: O(n)
# space: O(n)