func canMakeSubsequence(s string, t string) bool {
    if len(s) > len(t) {
        return false
    }

    left := make([]int, len(s)+1)
    right := make([]int, len(s)+1)

    // find earliest possible prefix positions
    j := 0
    for i := 0; i < len(s); i++ {
        for j < len(t) && s[i] != t[j] {
            j++
        }

        if j == len(t) {
            left[i+1] = len(t)+1
        } else {
            j++
            left[i+1] = j
        }
    }

    // fine latest possible suffix positions
    right[len(s)] = len(t)
    j = len(t) - 1
    for i := len(s) - 1; i >= 0; i-- {
        for j >= 0 && s[i] != t[j] {
            j--
        }

        if j < 0 {
            right[i] = -1
        } else {
            right[i] = j
            j--
        }
    }

    // check whether there is room for one replacement
    for i := 0; i < len(s); i++ {
        if left[i] < right[i+1] {
            return true
        }
    }

    return false
}

// string, two pointers
// time: O(n + m)
// space: O(n)