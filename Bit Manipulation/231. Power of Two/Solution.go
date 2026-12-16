func isPowerOfTwo(n int) bool {
    count := 0
    one := 1
    for n > 0 {
        if one & n == 1 {
            count++
        }
        if count > 1 {
            return false
        }
        n = n >> 1
    }
    return count == 1
}
