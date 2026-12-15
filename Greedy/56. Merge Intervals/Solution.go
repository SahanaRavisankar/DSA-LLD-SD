func merge(nums [][]int) [][]int {
    slices.SortFunc(nums, func (a, b []int) int {
        return cmp.Compare(a[0], b[0])
    })
    var list [][]int
    i, j, n, end := 0, 1, len (nums), nums[0][1]

    for j < n {
        for j < n && end >= nums[j][0] {
            j++
            end = int(math.Max(float64(end), float64(nums[j - 1][1])))
        }

        if j < n && end < nums[j][0] {
            list = append(list, []int{nums[i][0], end})
            i = j
            j++
            end = int(math.Max(float64(end), float64(nums[j - 1][1])))
        }
    }

    list = append(list, []int{nums[i][0], end})
    return list
}
