func minimumBuckets(hamsters string) int {
    n := len(hamsters)
    i := 0
    ans := 0
    for i < n {
        if hamsters[i] == 'H' {
            if i + 1 < n && hamsters[i+1] == '.' {
                ans++
                i += 2
            } else if i - 1 >= 0 && hamsters[i-1] == '.' {
                ans++
            } else {
                return -1
            }
        }
        i++
    }
    return ans
}

// greedy
// time: O(n)
// space: O(1)