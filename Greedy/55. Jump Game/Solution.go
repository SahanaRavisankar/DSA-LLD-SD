func canJump(nums []int) bool {
    i := 1
    max := nums[0]
    n := len(nums)

    for i < n && max >= i {
        max = int(math.Max(float64(max), float64(nums[i] + i)))
        i++
    }

    return max >= n - 1
}
