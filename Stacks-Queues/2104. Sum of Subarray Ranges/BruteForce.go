func subArrayRanges(nums []int) int64 {
    res := int64(0)
    for i := range nums {
        min := nums[i]
        max := nums[i]

        for j := i; j < len(nums); j++ {
            min = int(math.Min(float64(min), float64(nums[j])))
            max = int(math.Max(float64(max), float64(nums[j])))

            res += int64(max - min)
        }
    }

    return res
}
