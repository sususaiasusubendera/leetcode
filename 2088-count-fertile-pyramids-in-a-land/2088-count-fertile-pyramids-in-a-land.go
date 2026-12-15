func countPyramids(grid [][]int) int {
    m, n := len(grid), len(grid[0])
    ans := 0
    for r := 0; r < m; r++ {
        for c := 0; c < n; c++ {
            if grid[r][c] == 1 {
                // (r, c) is the apex
                i := r + 1
                for i < m {
                    valid := true
                    left, right := c - (i - r), c + (i - r)
                    if 0 <= left && right < n {
                        for j := left; j <= right; j++ {
                            if grid[i][j] != 1 {
                                valid = false
                                break
                            }
                        }

                        if valid {
                            ans++
                        }
                    } else {
                        valid = false
                    }

                    if !valid {
                        break
                    }

                    i++
                }

                // inverse
                i = r - 1
                for i >= 0 {
                    valid := true
                    left, right := c - (r - i), c + (r - i)
                    if 0 <= left && right < n {
                        for j := left; j <= right; j++ {
                            if grid[i][j] != 1 {
                                valid = false
                                break
                            }
                        }

                        if valid {
                            ans++
                        }
                    } else {
                        valid = false
                    }

                    if !valid {
                        break
                    }

                    i--
                }
            }
        }
    }

    return ans
}

// array, matrix
// time: O(mn*min(m, n)^2)
// space: O(1)