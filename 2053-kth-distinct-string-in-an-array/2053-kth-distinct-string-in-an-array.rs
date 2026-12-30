use std::collections::HashMap;

impl Solution {
    pub fn kth_distinct(arr: Vec<String>, k: i32) -> String {
        let k = k as usize;

        let mut m: HashMap<&String, i32> = HashMap::new();
        for s in arr.iter() {
            *m.entry(s).or_insert(0) += 1;
        }

        let mut new_arr: Vec<&String> = Vec::new();
        for s in arr.iter() {
            if m.get(s) == Some(&1) { // m.get(s) -> Option<&i32>
                new_arr.push(s);
            }
        }

        if new_arr.is_empty() || new_arr.len() < k {
            return String::new();
        }

        new_arr[k - 1].clone()
    }
}

// array, hash map, string
// time: O(n)
// space: O(n)