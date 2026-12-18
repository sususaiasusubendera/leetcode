func minimumCost(nums []int, cost []int, k int) int64 {
    preNums := make([]int64, len(nums)+1)
    preCost := make([]int64, len(cost)+1)
    for i := 0; i < len(nums); i++ {
        preNums[i+1] = preNums[i] + int64(nums[i])
        preCost[i+1] = preCost[i] + int64(cost[i])
    }

    dp := make([]int64, len(nums)+1)
    for i := 1; i < len(dp); i++ {
        for j := 0; j < i; j++ {
            val := dp[j] + (preNums[i]*(preCost[i]-preCost[j])) + (int64(k)*(preCost[len(cost)]-preCost[j]))
            if j == 0 || val < dp[i] {
                dp[i] = val
            }
        }
    }

    return dp[len(nums)]
}

// array, dp (bot-up), prefix sum
// time: O(n^2)
// space: O(n)

// ---

// n.b.
// (preNums[r+1] + k * i) * (preCost[r+1] - preCost[l])
// (preNums[i] + k * i) * (preCost[i] - preCost[j])

// preNums -> n
// preCost -> c
// i -> t

// (n[i] + kt) * (c[i] - c[j])
// n[i](c[i] - c[j]) + kt(c[i] - c[j])
// do the math thing to get the pattern
// n[i](c[i] - c[j]) + k(c[n] - c[j])