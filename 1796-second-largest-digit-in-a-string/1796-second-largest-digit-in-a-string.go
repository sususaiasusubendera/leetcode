func secondHighest(s string) int {
    m := map[int]bool{}
    digits := []int{}
    for i := 0; i < len(s); i++ {
        if '0' <= s[i] && s[i] <= '9' {
            d := int(s[i]-'0')
            if !m[d] {
                digits = append(digits, d)
            }
            m[d] = true
        }
    }

    if len(digits) < 2 {
        return -1
    }

    sort.Slice(digits, func(i, j int) bool {
        return digits[i] > digits[j]
    })

    return digits[1]
}

// hash map, string
// time: O(n)
// space: O(1)