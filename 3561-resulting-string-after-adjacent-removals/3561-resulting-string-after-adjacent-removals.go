func resultingString(s string) string {
    stack := []byte{}
    for i := 0; i < len(s); i++ {
        if len(stack) > 0 {
            diff := abs(int(stack[len(stack)-1])- int(s[i]))
            if diff == 1 || diff == 25 {
                stack = stack[:len(stack)-1]
            } else {
                stack = append(stack, s[i])
            }
        } else {
            stack = append(stack, s[i])
        }
    }
    return string(stack)
}

func abs(n int) int {
    if n < 0 {
        return -n
    }
    return n
}

// stack, string
// time: O(n)
// space: O(n)