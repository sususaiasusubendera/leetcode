func nthUglyNumber(n int, a int, b int, c int) int {
    da, db, dc := a, b, c
    lab := lcm(da, db)
    lbc := lcm(db, dc)
    lac := lcm(da, dc)
    labc := lcm(lab, dc)

    low, high := 1, 2_000_000_000
    for low < high {
        mid := low + ((high - low) / 2)
        if countUgly(mid, da, db, dc, lab, lbc, lac, labc) >= n {
            high = mid
        } else {
            low = mid + 1
        }
    }
    return low
}

func gcd(a, b int) int {
    for b != 0 {
        a, b = b, a%b
    }
    return a
}

func lcm(a, b int) int {
    return (a / gcd(a, b)) * b
}

func countUgly(x, a, b, c, lab, lbc, lac, labc int) int {
    return x/a + x/b + x/c - x/lab - x/lbc - x/lac + x/labc
}

// binary search, gcd, inclusion-exclusion principle, lcm
// time: O(log(2e9))
// space: O(1)