func appealSum(s string) int64 {
    last := make([]int, 26)
    for i := range last {
        last[i] = -1
    }

    n := len(s)
    ans := 0
    for i := 0; i < n; i++ {
        c := s[i] - 'a'
        ans += (i-last[c]) * (n-i)
        last[c] = i
    }

    return int64(ans)
}

// dp, string
// time: O(n)
// space: O(1)

// NB: a mind-bender problem :')