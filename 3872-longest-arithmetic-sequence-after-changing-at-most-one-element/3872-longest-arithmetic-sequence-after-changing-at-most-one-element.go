func longestArithmetic(nums []int) int {
    n := len(nums)

    // [2]int: length, diff
    pre, suf := make([][2]int, n+1), make([][2]int, n+1)

    pre[1] = [2]int{1, 0}
    for i := 1; i < n; i++ {
        d := nums[i] - nums[i-1]
        if d == pre[i][1] {
            pre[i+1] = [2]int{pre[i][0] + 1, d}
        } else {
            pre[i+1] = [2]int{2, d}
        }
    }

    suf[n-1] = [2]int{1, 0}
    for i := n-2; i >= 0; i-- {
        d := nums[i+1] - nums[i]
        if d == suf[i+1][1] {
            suf[i] = [2]int{suf[i+1][0] + 1, d}
        } else {
            suf[i] = [2]int{2, d}
        }
    }

    ans := 1
    for i := 0; i < n; i++ {
        if i == 0 {
            ans = max(ans, 1 + suf[i+1][0])
        } else if i == n-1 {
            ans = max(ans, pre[i][0] + 1)
        } else {
            d := nums[i+1] - nums[i-1]
            diff := d / 2

            if d % 2 == 0 { 
                preValid := pre[i][0] == 1 || pre[i][1] == diff
                sufValid := suf[i+1][0] == 1 || suf[i+1][1] == diff
                if preValid && sufValid {
                    ans = max(ans, pre[i][0] + 1 + suf[i+1][0])
                } else if preValid {
                    ans = max(ans, pre[i][0] + 2)
                } else if sufValid {
                    ans = max(ans, 2 + suf[i+1][0])
                }
            }

            ans = max(ans, pre[i][0] + 1)
            ans = max(ans, 1 + suf[i+1][0])
        }
    }

    return ans
}

// array, prefix suffix
// time: O(n)
// space: O(n)