func minBitFlips(start int, goal int) int {
    count := start ^ goal
    return countSet(count)
}

func countSet(count int) int {
    set := 0
    for count > 0 {
        set += count % 2
        count /= 2
    }
    return set
}
