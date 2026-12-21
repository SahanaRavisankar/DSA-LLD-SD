func minWindow(s string, t string) string {
    n := len(s)
    count := 0
    pair := make(map[byte]int)
    for i := range len(t) {
        pair[t[i]]++
        count++
    }

    i, j, min := 0, 0, math.MaxInt
    str := ""

    for j < n {
        if pair[s[j]] > 0 {
            count--
        }
        pair[s[j]]--

        for count == 0 && i < n && i <= j {
            if count == 0 {
                if min > j - i + 1 {
                    min = j - i + 1
                    str = s[i:j+1]
                }
            }
            pair[s[i]]++
            if pair[s[i]] > 0 {
                count++
            }
            i++
        }

        j++
    }

    return str
}
