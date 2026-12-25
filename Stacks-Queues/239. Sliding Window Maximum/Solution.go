func maxSlidingWindow(nums []int, k int) []int {
    var dq []int
    res := make([]int, len(nums) - k + 1)
    x := 0

    for i := 0; i < len(nums); i++ {
        if len(dq) != 0 && dq[0] <= i - k {
            dq = dq[1:]
        }

        for len(dq) != 0 && nums[dq[len(dq)-1]] <= nums[i] {
            dq = dq[:len(dq)-1]
        }

        dq = append(dq, i)
        if i >= k - 1 {
            res[x] = nums[dq[0]]
            x++
        }
    }

    return res
}
