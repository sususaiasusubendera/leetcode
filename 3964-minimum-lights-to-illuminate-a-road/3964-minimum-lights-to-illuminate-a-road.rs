impl Solution {
    pub fn min_lights(lights: Vec<i32>) -> i32 {
        let n = lights.len(); // usize

        let mut diff = vec![0; n + 1];
        for (i, &v) in lights.iter().enumerate() { // (usize, i32)
            if v != 0 {
                let v = v as usize;
                diff[i.saturating_sub(v)] += 1;
                diff[n.min(i + v + 1)] -= 1;
            }
        }

        let mut pre = vec![0; n + 1];
        for i in 0..n {
            pre[i + 1] = pre[i] + diff[i];
        }

        let mut count = 0;
        let mut add = 0;
        for i in 1..pre.len() {
            if add > 0 && pre[i] != 0 {
                count += 1;
                add = 0;
            } else if add == 3 && pre[i] == 0 {
                count += 1;
                add = 1;
            } else if pre[i] == 0 {
                add += 1;
            }
        }

        if add > 0 {
            count += 1;
        }

        count
    }
}

// array, diff arr, prefix sum
// time: O(n)
// space: O(n)