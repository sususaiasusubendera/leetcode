class Solution:
    def matchReplacement(self, s: str, sub: str, mappings: list[list[str]]) -> bool:
        m = {}
        for k, v in mappings:
            if k not in m:
                m[k] = set()
            m[k].add(v)
        
        for i in range(len(s) - len(sub) + 1):
            idx = i
            found = True
            for j in range(len(sub)):
                if s[idx] == sub[j] or s[idx] in m.get(sub[j], set()):
                    idx += 1
                    continue
                else:
                    found = False
                    break
            
            if found:
                return True

        return False

# array, hash map, string
# time: O(mn)
# space: O(k)