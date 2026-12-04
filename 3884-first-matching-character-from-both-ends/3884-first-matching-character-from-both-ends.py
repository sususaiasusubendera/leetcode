class Solution:
    def firstMatchingIndex(self, s: str) -> int:
        ans = 9999999999
        for i in range(len(s)):
            if s[i] == s[len(s) - i - 1]:
                ans = min(ans, i)
        if ans == 9999999999:
            return -1
        return ans

# string
# time: O(n)
# space: O(1)