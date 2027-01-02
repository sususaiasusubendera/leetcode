impl Solution {
    pub fn second_highest(s: String) -> i32 {
        let (mut first, mut second) = (-1, -1);
        
        for b in s.bytes() {
            if b.is_ascii_digit() {
                let num = (b - b'0') as i32;
                if first == -1 {
                    first = num;
                } else if num != first && num > first {
                    second = first;
                    first = num;
                } else if num != first && num > second {
                    second = num;
                }
            }
        }

        second
    }
}

// string
// time: O(n)
// space: O(1)