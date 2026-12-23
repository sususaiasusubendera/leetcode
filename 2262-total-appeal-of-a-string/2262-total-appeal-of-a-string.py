class Solution:
    def appealSum(self, s: str) -> int:
        last = [-1] * 26
        n = len(s)
        ans = 0
        for i, ch in enumerate(s):
            c = ord(ch) - ord('a')
            ans += (i - last[c]) * (n - i)
            last[c] = i
        return ans

# dp, string
# time: O(n)
# space: O(1)

# NB: a mind-bender problem :')