func asteroidCollision(nums []int) []int {
    n := len(nums)
    var stack []int
    for i := 0; i < n; i++ {
        for len(stack) != 0 && nums[i] < 0 && stack[len(stack)-1] > 0 && stack[len(stack)-1] < -nums[i] {
            stack = stack[:len(stack)-1]
        }

        if len(stack) == 0 || nums[i] > 0 {
            stack = append(stack, nums[i]);
        } else if len(stack) != 0 && nums[i] < 0 && stack[len(stack)-1] == -nums[i] {
            stack = stack[:len(stack)-1]
        } else if len(stack) != 0 && nums[i] < 0 && stack[len(stack)-1] < 0 {
            stack = append(stack, nums[i]);
        }
    }

    k := len(stack) - 1
    if k == -1 {
        return []int{}
    }
    res := make([]int, k + 1)
    for i := k; i >= 0; i-- {
        res[i] = stack[i];
    }

    return res
}
