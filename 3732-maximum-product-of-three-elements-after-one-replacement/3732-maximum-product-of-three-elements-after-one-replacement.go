func maxProduct(nums []int) int64 {
    mul := int64(100_000)

    sort.Slice(nums, func(i, j int) bool {
        return nums[i] < nums[j]
    })

    a := abs(int64(nums[0]) * int64(nums[1])) * mul
    b := abs(int64(nums[0]) * int64(nums[len(nums)-1])) * mul
    c := abs(int64(nums[len(nums)-2]) * int64(nums[len(nums)-1])) * mul

    return max(a, b, c)
}

func abs(n int64) int64 {
    if n < 0 {
        return -n
    }
    return n
}

// array, greedy, sorting
// time: O(nlog(n))
// space: O(1)