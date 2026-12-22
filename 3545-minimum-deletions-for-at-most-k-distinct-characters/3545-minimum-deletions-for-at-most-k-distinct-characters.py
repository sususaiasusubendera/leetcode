class Solution:
    def minDeletion(self, s: str, k: int) -> int:
        freq = {}

        for c in s:
            freq[c] = freq.get(c, 0) + 1
        
        if len(freq) <= k:
            return 0
        
        vals = sorted(freq.values())

        d = len(freq) - k
        return sum(vals[:d])

# hash map, sorting, string
# time: O(n + mlog(m))
# space: O(m)