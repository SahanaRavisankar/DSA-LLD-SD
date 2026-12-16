func lengthOfLongestSubstring(s string) int {
    n := len(s)
    if n == 0 || n == 1 {
        return n;
    }
    i, j := 0, 0
    count := make([]int, 128)
    max := 1

    for j < n {
        for j < n && count[s[j]] == 0 {
            count[s[j]]++
            max=int(math.Max(float64(max), float64(j-i+1)))
            j++
        }
        if j < n && count[s[j]] == 1 {
            for i < j && count[s[j]] == 1 {
                count[s[i]]--
                i++
            }
        }
    }

    return max
}
