import "math"

func eraseOverlapIntervals(intervals [][]int) int {
    end := math.MinInt
    slices.SortFunc(intervals, func(a, b []int) int {
        return cmp.Compare(a[0], b[0])
    })
    cnt := 0

    for _, nums := range intervals {
        if end == math.MinInt || end <= nums[0] {
            end = nums[1]
        } else {
            cnt++
            end = int(math.Min(float64(end), float64(nums[1])))
        }
    }

    return cnt
}