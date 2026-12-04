func smallestStringWithSwaps(s string, pairs [][]int) string {
    n := len(s)
    dsu := NewDSU(n)
    for _, pair := range pairs {
        a, b := pair[0], pair[1]
        dsu.Union(a, b)
    }

    groups := map[int][]int{}
    for i := 0; i < n; i++ {
        root := dsu.Find(i)
        groups[root] = append(groups[root], i)
    }

    res := make([]byte, n)
    for _, indices := range groups {
        chars := make([]byte, len(indices))
        for i, idx := range indices {
            chars[i] = s[idx]
        }

        sort.Slice(chars, func(i, j int) bool {
            return chars[i] < chars[j]
        })

        for i, idx := range indices {
            res[idx] = chars[i]
        }
    }

    return string(res)
}

type DSU struct {
    parent []int
    size   []int
}

func NewDSU(n int) *DSU {
    parent := make([]int, n)
    size := make([]int, n)
    for i := 0; i < n; i++ {
        parent[i] = i
        size[i] = 1
    }
    return &DSU{parent, size}
}

func (d *DSU) Find(x int) int {
    if d.parent[x] != x {
        d.parent[x] = d.Find(d.parent[x])
    }
    return d.parent[x]
}

func (d *DSU) Union(x, y int) {
    rootX, rootY := d.Find(x), d.Find(y)
    
    if rootX == rootY {
        return
    }

    if d.size[rootX] < d.size[rootY] {
        d.parent[rootX] = rootY
        d.size[rootY] += d.size[rootX]
    } else {
        d.parent[rootY] = rootX
        d.size[rootX] += d.size[rootY]
    }
}

// array, dsu
// time: O(nlog(n))
// space: O(n)