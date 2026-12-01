class Solution:
    def nthUglyNumber(self, n: int, a: int, b: int, c: int) -> int:
        da, db, dc = a, b, c
        lab = lcm(da, db)
        lbc = lcm(db, dc)
        lac = lcm(da, dc)
        labc = lcm(lab, dc)

        low, high = 1, 2_000_000_000
        while low < high:
            mid = low + ((high - low) // 2)
            if count_ugly(mid, da, db, dc, lab, lbc, lac, labc) >= n:
                high = mid
            else:
                low = mid + 1
        
        return low

def gcd(a: int, b: int) -> int:
    while b != 0:
        a, b = b, a % b
    return a

def lcm(a: int, b: int) -> int:
    return (a // gcd(a, b)) * b

def count_ugly(x: int, a: int, b: int, c: int, lab: int, lbc: int, lac: int, labc: int) -> int:
    return (x // a) + (x // b) + (x // c) - (x // lab) - (x // lbc) - (x // lac) + (x // labc)

# bin search, gcd, inclusion-exclusion principle, lcm
# time: O(log(2e9)) = O(1)
# space: O(1)