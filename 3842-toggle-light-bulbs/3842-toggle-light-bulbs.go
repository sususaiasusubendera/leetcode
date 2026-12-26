func toggleLightBulbs(bulbs []int) []int {
    m := map[int]int{}
    for _, bulb := range bulbs {
        m[bulb]++
    }

    b := make([]bool, 101)
    for k, v := range m {
        if v % 2 == 1 {
            b[k] = true
        }
    }

    ans := []int{}
    for i, ok := range b {
        if ok {
            ans = append(ans, i)
        }
    }

    return ans
}

// array, hash map
// time: O(n)
// space: O(n)