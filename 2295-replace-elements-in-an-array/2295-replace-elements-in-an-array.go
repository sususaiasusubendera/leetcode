func arrayChange(nums []int, operations [][]int) []int {
    m := map[int]int{} // num -> idx
    for i, num := range nums {
        m[num] = i
    }

    for _, op := range operations {
        before, after := op[0], op[1]
        idx := m[before]
        nums[idx] = after
        m[after] = idx
        delete(m, before)
    }

    return nums
}

// array, hash map
// time: O(n)
// space: O(n)