func checkValidString(s string) bool {
    var stk []int
    var star []int
    
    for i := 0; i < len(s); i++ {
        if s[i] == '(' {
            stk = append(stk, i)
        } else if s[i] == ')' {
            if len(stk) == 0 {
                if len(star) == 0 {
                    return false
                } else {
                    star = star[1:]
                }
            } else {
                stk = stk[:len(stk) - 1]
            }
        } else {
            star = append(star, i)
        }
    }

    for len(stk) > 0 && len(star) > 0 && stk[len(stk) - 1] < star[len(star) - 1] {
        stk = stk[:len(stk) - 1]
        star = star[:len(star) - 1]
    }

    return len(stk) == 0
}
