func trap(height []int) int {
    n := len(height)
    maxl := getMaxl(height, n)
    maxr := getMaxr(height, n)
    sum := 0
    for i := 0; i < n; i++ {
        sum += int(math.Min(float64(maxl[i]), float64(maxr[i]))) - height[i]
    }
    return sum
}

func getMaxl(height []int, n int) []int {
    maxl := make([]int, n)
    maxl[0] = height[0]
    for i := 1; i < n; i++ {
        maxl[i] = int(math.Max(float64(maxl[i-1]), float64(height[i])))
    }
    return maxl
}

func getMaxr(height []int, n int) []int {
    maxr := make([]int, n)
    maxr[n-1] = height[n-1]
    for i := n - 2; i >= 0; i-- {
        maxr[i] = int(math.Max(float64(maxr[i+1]), float64(height[i])))
    }
    return maxr
}
