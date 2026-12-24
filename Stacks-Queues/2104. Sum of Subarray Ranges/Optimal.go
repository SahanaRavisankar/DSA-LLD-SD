func subArrayRanges(nums []int) int64 {
    nsl := findNSL(nums)
    nsr := findNSR(nums)
    ngl := findNGL(nums)
    ngr := findNGR(nums)
    res := int64(0)

    for i := range nums {
        low := int64(int64(i - nsl[i]) * int64(nsr[i] - i))
        high := int64(int64(i - ngl[i]) * int64(ngr[i] - i))
        res += ((high - low) * int64(nums[i]))
    }

    return res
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
func findNGL(nums []int) []int {
    var stack []int
    n := len(nums)
    nsl := make([]int, n)
    for i := 0; i < n; i++ {
        for len(stack) != 0 && nums[stack[len(stack) - 1]] <= nums[i] {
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

func findNGR(nums []int) []int {
    var stack []int
    n := len(nums)
    nsr := make([]int, n)
    for i := n - 1; i >= 0; i-- {
        for len(stack) != 0 && nums[stack[len(stack) - 1]] < nums[i] {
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
