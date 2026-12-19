func isPrefixString(s string, words []string) bool {
    left, right := 0, 0

    for _, word := range words {
        right += len(word)

        if right > len(s) {
            return false
        }

        if s[left:right] == word {
            if right == len(s) {
                return true
            }
            left = right
        } else {
            return false
        }
    }

    return false
}

// array, two pointers, string
// time: O(n)
// space: O(1)