func matchReplacement(s string, sub string, mappings [][]byte) bool {
    m := map[byte]map[byte]struct{}{}
    for i := 0; i < len(mappings); i++ {
        k, v := mappings[i][0], mappings[i][1]
        if _, ok := m[k]; !ok {
            m[k] = map[byte]struct{}{}
        }
        m[k][v] = struct{}{}
    }

    for i := 0; i <= len(s) - len(sub); i++ {
        idx := i
        found := true
        for j := 0; j < len(sub); j++ {
            if s[idx] == sub[j] {
                idx++
                continue
            } else if _, ok := m[sub[j]][s[idx]]; ok {
                idx++
                continue
            } else {
                found = false
                break
            }
        }

        if found {
            return true
        }
    }

    return false
}

// array, hash map, string
// time: O(mn)
// space: O(1)