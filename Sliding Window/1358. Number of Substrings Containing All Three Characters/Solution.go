func numberOfSubstrings(s string) int {
    i, j, count, n := 0, 0, 0, len(s)
    a, b, c := 0, 0, 0

    for j < n {
        if s[j] == 'a' {
            a++
        } else if s[j] == 'b' {
            b++
        } else {
            c++
        }

        for a > 0 && b > 0 && c > 0 {
            count += n - j
            if s[i] == 'a' {
                a--
            } else if s[i] == 'b' {
                b--
            } else {
                c--
            }
            i++
        }

        j++
    }

    return count
}
