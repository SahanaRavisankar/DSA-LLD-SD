func removeKdigits(nums string, k int) string {
    var stack []byte
    n := len(nums)
    for i := 0; i < n; i++ {
        for len(stack) != 0 && stack[len(stack) - 1] > nums[i] && k > 0 {
            stack = stack[:len(stack) - 1]
            k--
        }
        stack = append(stack, nums[i]);
    }

    for k > 0 {
        stack = stack[:len(stack) - 1]
        k--
    }

    skip := 0
    for skip < len(stack) && stack[skip] == '0' {
        skip++
    }
    res := string(stack[skip:])
    if res == "" {
        return "0"
    }

    return res
}
