func maxScore(nums []int, k int) int {
    max := 0
    sum := 0
    cnt := 0
    n := len(nums)
    i := n - k

    for t := 0; t <= k; t++ {
        for cnt < k {
            sum += nums[i]
            i = (i + 1) % n
            cnt++
        }
        max = int(math.Max(float64(max), float64(sum)))
        sum -= nums[(n - k + t) % n]
        cnt--
    }

    return max
}
