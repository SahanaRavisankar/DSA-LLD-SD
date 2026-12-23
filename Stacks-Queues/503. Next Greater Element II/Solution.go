func nextGreaterElements(nums []int) []int {
    var stack []int
    n := len(nums)
    res := make([]int, n)
    for i := range nums {
        res[i] = -1
    }

    for i := 2*n-1; i >= 0; i-- {
        for len(stack)!=0 && stack[len(stack)-1] <= nums[i%n] {
            stack = stack[:len(stack)-1]
        }
        if len(stack) != 0 && i < n {
            res[i] = stack[len(stack)-1]
        }
        stack = append(stack, nums[i%n])
    }

    return res
}
