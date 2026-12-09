func friendRequests(n int, restrictions [][]int, requests [][]int) []bool {
    ans := make([]bool, len(requests))
    dsu := NewDSU(n)
    for i, req := range requests {
        u, v := req[0], req[1]
        
        // find root
        ru := dsu.Find(u)
        rv := dsu.Find(v)

        valid := true
        for _, res := range restrictions {
            x, y := res[0], res[1]

            // find root
            rx := dsu.Find(x)
            ry := dsu.Find(y)

            if (rx == ru && ry == rv) || (rx == rv && ry == ru) {
                valid = false
                break
            }
        }

        if valid {
            dsu.Union(u, v)
            ans[i] = true
        }
    }

    return ans
}

type DSU struct {
    parent []int
    size []int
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

func (d *DSU) Union(a, b int) {
    ra, rb := d.Find(a), d.Find(b)
    if ra == rb {
        return
    }
    if d.size[ra] < d.size[rb] {
        d.parent[ra] = rb
        d.size[rb] += d.size[ra] 
    } else {
        d.parent[rb] = ra
        d.size[ra] += d.size[rb]
    }
}

// dsu/union-find
// time: O(n + qr\alpha(n))
// space: O(n + q)