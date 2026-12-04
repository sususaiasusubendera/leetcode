func firstMatchingIndex(s string) int {
    ans := 9999999999
    for i := 0; i < len(s); i++ {
        if s[i] == s[len(s)-i-1] {
            ans = min(ans, i)
        }
    }
    if ans == 9999999999 {
        return -1
    }
    return ans
}

// string
// time: O(n)
// space: O(1)