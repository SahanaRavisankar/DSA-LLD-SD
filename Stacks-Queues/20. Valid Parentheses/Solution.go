func isValid(s string) bool {
    var stack []byte
    for i := range len(s) {
        if s[i] == '(' || s[i] == '{' || s[i] == '[' {
            stack = append(stack, s[i])
        } else {
            if len(stack) == 0 {
                return false
            } else if (s[i] == '}' && stack[len(stack) - 1] == '{') || (s[i] == ']' && stack[len(stack) - 1] == '[') || (s[i] == ')' && stack[len(stack) - 1] == '(') {
                stack = stack[:len(stack) - 1]
            } else {
                return false
            }
        }
    }

    return len(stack) == 0
}
