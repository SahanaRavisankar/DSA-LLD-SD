func totalFruit(nums []int) int {
    n1, n2, c1, c2 := nums[0], nums[0], 0, 0
    max, i, j := 0, 0, 0
    n := len(nums)

    for j < n {
        if n1 == nums[j] {
            j++
            c1++
        } else if nums[j] == n2 {
            c2++
            j++
        } else if c1 == 0 {
            n1 = nums[j]
            c1++
            j++
        } else if c2 == 0 {
            n2 = nums[j]
            c2++
            j++
        } else if n1 == nums[i] {
            i++
            c1--
        } else {
            c2--
            i++
        }

        max = int(math.Max(float64(max), float64(c1 + c2)))
    }

    return max
}
