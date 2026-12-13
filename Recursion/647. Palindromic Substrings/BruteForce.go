func countSubstrings(s string) int {
    n := len(s)
    count := 0

    for i := 0; i < n; i++ {
        for j := i; j < n; j++ {
            if check(i, j, s) {
                count++
            }
        }
    }

    return count
}

func check(i, j int, s string) bool {
    for i < j {
        if s[i] != s[j] {
            return false
        }
        i++
        j--
    }
    return true
}
