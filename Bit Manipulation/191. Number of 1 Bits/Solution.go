func hammingWeight(n int) int {
    count := 0
    one := 1
    for n > 0 {
        if one & n == 1 {
            count++
        }
        n = n >> 1
    }
    return count
}
