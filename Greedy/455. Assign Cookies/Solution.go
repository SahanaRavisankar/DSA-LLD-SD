func findContentChildren(g []int, s []int) int {
    slices.Sort(g)
    slices.Sort(s)
    i, j, cnt := 0, 0, 0

    for i < len(g) && j < len(s) {
        if g[i] <= s[j] {
            i++
            cnt++
        }
        j++
    }

    return cnt
}
