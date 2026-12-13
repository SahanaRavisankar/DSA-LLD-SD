func countSubstrings(s string) int {
    n := len(s)
    count := 0
    t := make([][]int, n)
    for i := range t {
        t[i] = make([]int, n)
    }

    for i := 0; i < n; i++ {
        for j := i; j < n; j++ {
            if check(i, j, s, t) == 1 {
                count++
            }
        }
    }

    return count
}

func check(i, j int, s string, t [][]int) int {
    if i >= j {
        t[i][j] = 1
        return 1
    }

    if t[i][j] != 0 {
        return t[i][j]
    }

    if s[i] == s[j] {
        t[i][j] = check(i + 1,  j - 1, s, t)
        return t[i][j]
    }
    
	t[i][j] = -1
    return -1
}
