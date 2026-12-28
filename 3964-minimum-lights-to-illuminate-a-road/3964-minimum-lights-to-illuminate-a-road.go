func minLights(lights []int) int {
    n := len(lights)

    diff := make([]int, n+1)
    for i := 0; i < n; i++ {
        if lights[i] != 0 {
            v := lights[i]
            diff[max(0, i-v)]++
            diff[min(n, i+v+1)]--
        }
    }

    pre := make([]int, n+1) // prefix sum for light coverage
    for i := 0; i < n; i++ {
        pre[i+1] = pre[i] + diff[i]
    }

    count := 0
    add := 0
    for i := 1; i < len(pre); i++ {
        if add > 0 && pre[i] != 0 {
            count++
            add = 0
        } else if add == 3 && pre[i] == 0 {
            count++
            add = 1
        } else if pre[i] == 0 {
            add++
        }
    }

    if add > 0 {
        count++
    }

    return count
}

// array, diff arr, prefix sum
// time: O(n)
// space: O(n)