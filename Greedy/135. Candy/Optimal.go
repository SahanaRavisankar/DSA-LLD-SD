func candy(nums []int) int {
    n := len(nums)
    candy := n
    i := 1

    for i < n {
        for i < n && nums[i] == nums[i - 1] {
            i++
            continue
        }

        peak := 0
        for i < n && nums[i] > nums[i - 1] {
            peak++
            candy += peak
            i++
            if i == n {
                return candy
            }
        }

        dip := 0
        for i < n && nums[i] < nums[i - 1] {
            dip++
            candy += dip
            i++
        }

        candy -= int(math.Min(float64(dip), float64(peak)))
    }

    return candy
}
