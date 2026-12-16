func maxScore(cardPoints []int, k int) int {
    max := 0

    for i := 0; i <= k; i++ {
        sum := 0
        for j := 0; j < k - i; j++ {
            sum += cardPoints[j]
        }
        for j := len(cardPoints) - 1; j >= len(cardPoints) - i; j-- {
            sum += cardPoints[j]
        }
        max = int(math.Max(float64(max), float64(sum)))
    }

    return max
}
