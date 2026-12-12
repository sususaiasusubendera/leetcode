class Solution:
    def maxProduct(self, nums: List[int]) -> int:
        mul = 100_000
        nums.sort()

        a = abs(nums[0] * nums[1]) * mul
        b = abs(nums[0] * nums[len(nums)-1]) * mul
        c = abs(nums[len(nums)-2] * nums[len(nums)-1]) * mul

        return max(a, b , c)
        
# array, greedy, sorting
# time: O(nlog(n))
# space: O(1)