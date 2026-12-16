func checkValidString(s string) bool {
    n := len(s)
    dp := make([][]bool, n + 1)
    for i := 0; i <= n; i++ {
        dp[i] = make([]bool, n + 2)
        for j := 0; j <= n + 1; j++ {
            dp[i][j] = false
        }
    }
    dp[n][0] = true

    for i := n - 1; i >= 0; i-- {
        for open := 0; open <= n; open++ {
            valid := false

            if s[i] == '*' {
                valid = valid || dp[i + 1][open + 1]
                valid = valid || dp[i + 1][open]
                if open > 0 {
                    valid = valid || dp[i + 1][open - 1]
                }
            } else if s[i] == '(' {
                valid = valid || dp[i + 1][open + 1]
            } else if open > 0 {
                valid = valid || dp[i + 1][open - 1]
            }

            dp[i][open] = valid
        }
    }

    return dp[0][0]
}
