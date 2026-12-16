func checkValidString(s string) bool {
    return solve(s, "", 0, len(s))
}

func solve(s, curr string, i, n int) bool {
    if i == n {
        return isValid(curr, len(curr))
    }

    if s[i] != '*' {
        return solve(s, curr + string(s[i]), i + 1, n)
    }

    if solve(s, curr + string('('), i + 1, n) {
        return true
    } else if solve(s, curr + string(')'), i + 1, n) {
        return true
    } else {
        return solve(s, curr, i + 1, n)
    }
}

func isValid(s string, n int) bool {
    i := 0
    stk := ""
    for i < n {
        if s[i] == '(' {
            stk += string(s[i])
        } else {
            if len(stk) == 0 {
                return false
            } else {
                stk = stk[:len(stk) - 1]
            }
        }
        i++
    }
    return len(stk) == 0
}
