func insert(nums [][]int, merge []int) [][]int {
    i := 0
    n := len(nums)
    if n == 0 {
        return [][]int{merge}
    }
    var res [][]int

    for i < n && nums[i][1] < merge[0] {
        res = append(res, nums[i])
        i++
    }

    j := i
    for j < n && nums[j][0] <= merge[1] {
        j++
    }

    min := merge[0]
    if i < n {
        min = int(math.Min(float64(merge[0]), float64(nums[i][0])))
    }
    max := merge[1]
    if j - 1 >= 0 {
        max = int(math.Max(float64(merge[1]), float64(nums[j - 1][1])))
    }
    res = append(res, []int{min, max})
    i = j

    for i < n {
        res = append(res, nums[i])
        i++
    }

    return res
}
