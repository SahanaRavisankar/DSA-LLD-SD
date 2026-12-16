func candy(nums []int) int {
    n := len(nums)
    count := make([]int, n)
    for i := 0; i < n; i++ {
        count[i] = 1
    }

    for i := 1; i < n; i++ {
        if nums[i] > nums[i - 1] {
            count[i] = int(math.Max(float64(count[i]), float64(count[i - 1] + 1)))
        }
    }

    for i := n - 2; i >= 0; i-- {
        if nums[i] > nums[i + 1] {
            count[i] = int(math.Max(float64(count[i]), float64(count[i + 1] + 1)))
        }
    }

    sum := 0
    for i := 0; i < n; i++ {
        sum += count[i]
    }

    return sum
}
