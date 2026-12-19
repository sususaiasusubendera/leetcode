class Solution:
    def isPrefixString(self, s: str, words: list[str]) -> bool:
        left, right = 0, 0
        for word in words:
            right += len(word)
            if right > len(s):
                return False
            if s[left:right] == word:
                if right == len(s):
                    return True
                left = right
            else:
                return False
        return False

# array, two pointers, string
# time: O(n)
# space: O(1)