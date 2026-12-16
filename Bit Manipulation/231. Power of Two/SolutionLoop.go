func isPowerOfTwo(n int) bool {
    return hammingWeight(n) == 1
}

func hammingWeight(n int) int {
    count := 0
    for n > 0 {
        count += n % 2
        n /= 2
    }
    return count
}
