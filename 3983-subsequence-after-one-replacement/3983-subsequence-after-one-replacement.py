class Solution:
    def canMakeSubsequence(self, s: str, t: str) -> bool:
        if len(s) > len(t):
            return False
        
        left = [0] * (len(s) + 1)
        right = [0] * (len(s) + 1)

        # find earliest possible prefix positions
        j = 0
        for i in range(len(s)):
            while j < len(t) and s[i] != t[j]:
                j += 1
            
            if j == len(t):
                left[i + 1] = len(t) + 1 # sentine for not valid idx
            else:
                j += 1
                left[i + 1] = j
        
        # find earliest possible suffix positions
        right[len(s)] = len(t)
        j = len(t) - 1
        for i in range(len(s) - 1, -1, -1):
            while j >= 0 and s[i] != t[j]:
                j -= 1

            if j < 0:
                right[i] = -1
            else:
                right[i] = j
                j -= 1
        
        for i in range(len(s)):
            if left[i] < right[i + 1]:
                return True
        
        return False

# string, two pointers
# time: O(n + m)
# space: O(n)