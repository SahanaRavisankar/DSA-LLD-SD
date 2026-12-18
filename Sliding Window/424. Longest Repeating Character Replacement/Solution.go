func characterReplacement(s string, k int) int {
    set := make(map[byte]struct{})
    n := len(s)
    max := 0
    for i := range s {
        set[s[i]] = struct{}{}
    }

    for ch := range set {
        get := solve(n, k, s, ch)
        max = int(math.Max(float64(max), float64(get)))
    }

    return max
}

func solve(n, k int, s string, ch byte) int {
    r, l, k_, max := 0, 0, 0, 0

    for ; r < n; r++ {
        if s[r] != ch {
            k_++
        }

        for k_ > k {
            if s[l] != ch {
                k_--
            }
            l++
        }

        max = int(math.Max(float64(max), float64(r - l + 1)))
    }

    return max
}
