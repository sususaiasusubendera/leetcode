func kthDistinct(arr []string, k int) string {
    m := map[string]int{}
    for _, s := range arr {
        m[s]++
    }

    newArr := []string{}
    for _, s := range arr {
        if m[s] == 1 {
            newArr = append(newArr, s)
        }
    }

    if len(newArr) == 0 || len(newArr) < k {
        return ""
    }

    return newArr[k-1]
}

// array, hash map, string
// time: O(n)
// space: O(n)