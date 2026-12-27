class Solution:
    def toggleLightBulbs(self, bulbs: list[int]) -> list[int]:
        m = {}
        for b in bulbs:
            m[b] = m.get(b, 0) + 1

        b = [False] * 101
        for k in m:
            if m[k] % 2 == 1:
                b[k] = True
        
        ans = []
        for i, ok in enumerate(b):
            if ok:
                ans.append(i)
        
        return ans

# array, hash map
# time: O(n)
# space: O(n)