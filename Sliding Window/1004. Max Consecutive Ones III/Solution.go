func longestOnes(nums []int, k int) int {
    l, r, z, max, n := 0, 0, 0, 0, len(nums)

    for ; r < n; r++ {
        if nums[r] == 0 {
            z++
        }
        
        if z > k {
            if nums[l] == 0 {
                z--
            }
            l++
        }

        max = int(math.Max(float64(max), float64(r - l + 1)))
    }

    return max
}
