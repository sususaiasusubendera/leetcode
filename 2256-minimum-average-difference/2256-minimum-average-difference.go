func minimumAverageDifference(nums []int) int {
    n := len(nums)
    pre := make([]int, n+1)
    for i, num := range nums {
        pre[i+1] = pre[i] + num
    }

    avgDiff := 9_999_999
    idx := -1
    for i := 0; i < n; i++ {
        a := (pre[i+1])/(i+1)
        b := pre[n]-pre[i+1]
        if n-i-1 == 0 {
            b = 0
        } else {
            b /= n-i-1
        }
        curr := abs(a-b)

        if curr < avgDiff {
            avgDiff = curr
            idx = i
        }
    }

    return idx
}

func abs(n int) int {
    if n < 0 {
        return -n
    }
    return n
}

// array, prefix sum
// time: O(n)
// space: O(n)