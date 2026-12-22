func minDeletion(s string, k int) int {
	m := map[byte]int{}
	c := []byte{}
	for i := 0; i < len(s); i++ {
		m[s[i]]++
	}

	if len(m) > k {
        for k := range m {
            c = append(c, k)
        }

		sort.Slice(c, func(i, j int) bool {
			return m[c[i]] < m[c[j]]
		})
        ans := 0
        d := len(m) - k
        for i := 0; i < d; i++ {
            ans += m[c[i]]
        }
        return ans
	}
	return 0
}

// hash map, sorting, string
// time: O(n + mlog(m))
// space: O(n)