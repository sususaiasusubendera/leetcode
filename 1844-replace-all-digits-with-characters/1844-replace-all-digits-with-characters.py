class Solution:
    def replaceDigits(self, s: str) -> str:
        l = list(s)
        for i in range(len(l)):
            if i % 2 == 1:
                l[i] = chr((ord(l[i - 1]) - ord('a')) + (ord(l[i]) - ord('0')) + ord('a'))
        return "".join(l)

# string
# time: O(n)
# space: O(n)