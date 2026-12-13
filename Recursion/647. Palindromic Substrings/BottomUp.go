func countSubstrings(s string) int {
    n := len(s)
    count := 0
    dp := make([][]bool, n)
    for i := range dp {
        dp[i] = make([]bool, n)
    }

    for l := 1; l <= n; l++ {
        for i := 0; l + i - 1 < n; i++ {
            j := l + i - 1
            if i == j {
                dp[i][j] = true
            } else if i + 1 == j {
                dp[i][j] = s[i] == s[j]
            } else {
                dp[i][j] = s[i] == s[j] && dp[i + 1][j - 1]
            }
            if dp[i][j] {
                count++
            }
        }
    }

    return count
}
