func findFarmland(land [][]int) [][]int {
    m, n := len(land), len(land[0])

    visited := make([][]bool, m)
    for i := range visited {
        visited[i] = make([]bool, n)
    }
    
    ans := [][]int{}
    dirs := [][]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} // right, down, left, up
    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if !visited[i][j] && land[i][j] == 1 {
                q := [][]int{{i, j}}
                minX, minY := 999, 999
                maxX, maxY := -1, -1
                visited[i][j] = true
                for len(q) > 0 {
                    curr := q[0]
                    q = q[1:] // pop
                    minX = min(minX, curr[0])
                    minY = min(minY, curr[1])
                    maxX = max(maxX, curr[0])
                    maxY = max(maxY, curr[1])
                    for _, d := range dirs {
                        nx, ny := curr[0]+d[0], curr[1]+d[1]
                        if 0 <= nx && nx < m && 0 <= ny && ny < n && !visited[nx][ny] && land[nx][ny] == 1 {
                            visited[nx][ny] = true
                            q = append(q, []int{nx, ny})
                        }
                    }
                }

                ans = append(ans, []int{minX, minY, maxX, maxY})
            }
        }
    }

    return ans
}

// array, bfs, matrix
// time: O(mn)
// space: O(mn)