class Solution:
    def findFarmland(self, land: list[list[int]]) -> list[list[int]]:
        m, n = len(land), len(land[0])

        visited = [[False for _ in range(n)] for _ in range(m)]

        ans = []
        dirs = [(0, 1), (1, 0), (0, -1), (-1, 0)] # right, down, left, up
        for i in range(m):
            for j in range(n):
                if not visited[i][j] and land[i][j] == 1:
                    q = deque()
                    q.append((i, j))
                    min_x, min_y = 999, 999
                    max_x, max_y = -1, -1
                    visited[i][j] = True
                    while q:
                        x, y = q.popleft() # curr
                        min_x = min(min_x, x)
                        min_y = min(min_y, y)
                        max_x = max(max_x, x)
                        max_y = max(max_y, y)
                        for xx, yy in dirs:
                            nx, ny = x + xx, y + yy
                            if 0 <= nx < m and 0 <= ny < n and not visited[nx][ny] and land[nx][ny]:
                                visited[nx][ny] = True
                                q.append((nx, ny))
                    ans.append([min_x, min_y, max_x, max_y])
        return ans

# array, bfs, matrix
# time: O(mn)
# space: O(mn)