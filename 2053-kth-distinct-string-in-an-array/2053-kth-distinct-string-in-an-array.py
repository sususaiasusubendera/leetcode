class Solution:
    def kthDistinct(self, arr: list[str], k: int) -> str:
        m = {}
        for s in arr:
            m[s] = m.get(s, 0) + 1
        
        new_arr = []
        for s in arr:
            if m[s] == 1:
                new_arr.append(s)
        
        if len(new_arr) == 0 or len(new_arr) < k:
            return ""
        
        return new_arr[k - 1]

# array, hash map, string
# time: O(n)
# space: O(n)