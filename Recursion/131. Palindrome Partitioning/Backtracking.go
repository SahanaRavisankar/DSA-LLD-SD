func partition(s string) [][]string {
    var res [][]string
    var list []string
    solve(0, s, len(s), &res, &list)
    return res
}

func solve(idx int, s string, n int, res* [][]string, list* []string) {
    if idx == n {
        temp := make([]string, len(*list))
        copy(temp, *list)
        *res = append(*res, temp)
        return
    }

    for i := idx; i < n; i++ {
        if check(idx, i, s) {
            *list = append(*list, s[idx : i + 1])
            solve(i + 1, s, n, res, list)
            *list = (*list)[: len(*list) - 1]
        }
    }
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
