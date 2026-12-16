func checkValidString(s string) bool {
    n := len(s)
    res := make([][]int, n)
    for i := 0; i < n; i++ {
        res[i] = make([]int, n)
        for j := 0; j < n; j++ {
            res[i][j] = -1
        }
    }

    return solve(s, 0, 0, &res);
}

func solve(s string, i, open int, res* [][]int) bool {
    if i == len(s) {
        return open == 0
    }

    if (*res)[i][open] != -1 {
        return (*res)[i][open] == 1
    }

    valid := false

    if s[i] == '*' {
        valid = valid || solve(s, i + 1, open + 1, res)
        valid = valid || solve(s, i + 1, open, res)
        if open > 0 {
            valid = valid || solve(s, i + 1, open - 1, res)
        }
    } else if s[i] == '(' {
        valid = valid || solve(s, i + 1, open + 1, res)
    } else {
        if open > 0 {
            valid = valid || solve(s, i + 1, open - 1, res)
        }
    }

    if valid {
        (*res)[i][open] = 1
    } else {
        (*res)[i][open] = 0
    }

    return valid
}
