class Solution:
    def minimumCost(self, nums: List[int], cost: List[int], k: int) -> int:
        n = len(nums)

        pre_nums = [0] * (n + 1)
        pre_cost = [0] * (n + 1)
        for i in range(n):
            pre_nums[i + 1] = pre_nums[i] + nums[i]
            pre_cost[i + 1] = pre_cost[i] + cost[i]
        
        dp = [0] * (n + 1)
        for i in range(1, len(dp)):
            for j in range(0, i):
                val = dp[j] + (pre_nums[i] * (pre_cost[i] - pre_cost[j])) + (k * (pre_cost[n] - pre_cost[j]))
                if j == 0 or val < dp[i]:
                    dp[i] = val
        
        return dp[n]

# array, dp (bot-up), prefix sum
# time: O(n^2)
# space: O(n)