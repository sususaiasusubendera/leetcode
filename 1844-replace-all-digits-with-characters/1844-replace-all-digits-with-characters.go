func replaceDigits(s string) string {
    b := []byte(s)
    for i := 0; i < len(b); i++ {
        if i % 2 == 1 {
            b[i] = byte(int(b[i-1]-'a') + int(b[i]-'0') + 'a')
        }
    }
    return string(b)
}

// string
// time: O(n)
// space: O(n)