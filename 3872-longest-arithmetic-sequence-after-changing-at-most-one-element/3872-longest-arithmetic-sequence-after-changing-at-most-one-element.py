class Solution:
    def longestArithmetic(self, nums: List[int]) -> int:
        n = len(nums)

        # [length, diff]
        pre = [[0, 0] for _ in range(n + 1)]
        suf = [[0, 0] for _ in range(n + 1)]

        pre[1] = [1, 0]
        for i in range(1, n):
            d = nums[i] - nums[i - 1]
            if d == pre[i][1]:
                pre[i + 1] = [pre[i][0] + 1, d]
            else:
                pre[i + 1] = [2, d]
        
        suf[n - 1] = [1, 0]
        for i in range(n - 2, -1, -1):
            d = nums[i + 1] - nums[i]
            if d == suf[i + 1][1]:
                suf[i] = [suf[i + 1][0] + 1, d]
            else:
                suf[i] = [2, d]
        
        ans = 1
        for i in range(n):
            if i == 0:
                ans = max(ans, 1 + suf[i + 1][0])
            elif i == n - 1:
                ans = max(ans, pre[i][0] + 1)
            else:
                d = nums[i + 1] - nums[i - 1]
                diff = d // 2
                if d % 2 == 0:
                    pre_valid = pre[i][0] == 1 or pre[i][1] == diff
                    suf_valid = suf[i + 1][0] == 1 or suf[i + 1][1] == diff
                    if pre_valid and suf_valid:
                        ans = max(ans, pre[i][0] + 1 + suf[i + 1][0])
                    elif pre_valid:
                        ans = max(ans, pre[i][0] + 2)
                    elif suf_valid:
                        ans = max(ans, 2 + suf[i + 1][0])
            
            # keep prefix or suffix + 1 replaced element
            ans = max(ans, pre[i][0] + 1)
            ans = max(ans, 1 + suf[i + 1][0])   
    
        return ans

# array, prefix suffix dp
# time: O(n)
# space: O(n)