class Solution:
    def arrayChange(self, nums: list[int], operations: list[list[int]]) -> list[int]:
        m = {}
        for i, num in enumerate(nums):
            m[num] = i
        
        for op in operations:
            before, after = op[0], op[1]
            idx = m[before]
            nums[idx] = after
            m[after] = idx
            m.pop(before, None)
        
        return nums

# array, hash map
# time: O(n)
# space: O(n)