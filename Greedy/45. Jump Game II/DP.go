func jump(nums []int) int {
    n := len(nums)
    dp := make([][]int, n)
    for i := range n {
        dp[i] = make([]int, n)
        for j := 0; j < n; j++ {
            dp[i][j] = -1
        }
    }

    return solve(0, 0, nums, n, &dp)
}

func solve(i, jump int, nums []int, n int, dp* [][]int) int {
    if i >= n - 1 {
        return jump
    }

    if (*dp)[i][jump] != -1 {
        return (*dp)[i][jump]
    }

    min := math.MaxInt
    for idx := 1; idx <= nums[i]; idx++ {
        check := solve(i + idx, jump + 1, nums, n, dp);
        min = int(math.Min(float64(min), float64(check)))
    }
    (*dp)[i][jump] = min
    return min
}
