class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        n = len(nums)
        if n == 1:
            return 1
        
        pre = [0] * (n + 1)
        suf = [0] * (n + 1)

        pre[1] = 1
        for i in range(1, n):
            if nums[i] >= nums[i - 1]:
                pre[i + 1] = pre[i] + 1
            else:
                pre[i + 1] = 1
        
        suf[n - 1] = 1
        for i in range(n - 2, -1, -1):
            if nums[i] <= nums[i + 1]:
                suf[i] = suf[i + 1] + 1
            else:
                suf[i] = 1

        ans = 0
        for i in range(n):
            if i == 0:
                ans = max(ans, 1 + suf[i + 1])
            elif i == n - 1:
                ans = max(ans, pre[i] + 1)
            else:
                if nums[i - 1] <= nums[i + 1]:
                    ans = max(ans, pre[i] + 1 + suf[i + 1])
                else:
                    ans = max(ans, 1 + max(pre[i], suf[i + 1]))
        
        return ans

# array, prefix-suffix dp
# time: O(n)
# space: O(n)