class Solution:
    def secondHighest(self, s: str) -> int:
        m = set()
        digits = []

        for c in s:
            if '0' <= c <= '9':
                d = int(ord(c) - ord('0'))
                if d not in m:
                    digits.append(d)
                m.add(d)

        if len(digits) < 2:
            return -1

        digits.sort(reverse=True)

        return digits[1]

# hash map, string
# time: O(nlog(n))
# space: O(1)