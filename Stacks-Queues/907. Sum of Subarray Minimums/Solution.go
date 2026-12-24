func sumSubarrayMins(nums []int) int {
    nsl := findNSL(nums)
    nsr := findNSR(nums)
    res := 0
    mod := int64(1_000_000_007)

    for i := range nums {
        left := int64(i - nsl[i])
        right := int64(nsr[i] - i)
        res += int(((left * right)%mod * int64(nums[i])) % mod)
    }

    return res % int(mod)
}

func findNSL(nums []int) []int {
    var stack []int
    n := len(nums)
    nsl := make([]int, n)
    for i := 0; i < n; i++ {
        for len(stack) != 0 && nums[stack[len(stack) - 1]] >= nums[i] {
            stack = stack[:len(stack) - 1]
        }

        if len(stack) == 0 {
            nsl[i] = -1
        } else {
            nsl[i] = stack[len(stack) - 1]
        }

        stack = append(stack, i)
    }

    return nsl
}

func findNSR(nums []int) []int {
    var stack []int
    n := len(nums)
    nsr := make([]int, n)
    for i := n - 1; i >= 0; i-- {
        for len(stack) != 0 && nums[stack[len(stack) - 1]] > nums[i] {
            stack = stack[:len(stack) - 1]
        }

        if len(stack) == 0 {
            nsr[i] = n
        } else {
            nsr[i] = stack[len(stack) - 1]
        }

        stack = append(stack, i)
    }

    return nsr
}
