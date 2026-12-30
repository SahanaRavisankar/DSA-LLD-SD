func largestRectangleArea(nums []int) int {
    nsr := getnsr(nums)
    nsl := getnsl(nums)
    max := 0
    for i := 0; i < len(nums); i++ {
        area := (nsr[i]-nsl[i]-1) * nums[i]
        max = int(math.Max(float64(max), float64(area)))
    }
    return max
}

func getnsr(nums []int) []int {
    n := len(nums)
    nsr := make([]int, n)
    var stack []int
    for i := n-1; i >= 0; i-- {
        for len(stack) != 0 && nums[stack[len(stack)-1]] >= nums[i] {
            stack = stack[:len(stack)-1]
        }
        if len(stack) == 0 {
            nsr[i] = n
        } else {
            nsr[i] = stack[len(stack)-1]
        }
        stack = append(stack, i)
    }
    return nsr
}

func getnsl(nums []int) []int {
    n := len(nums)
    nsl := make([]int, n)
    var stack []int
    for i := 0; i < n; i++ {
        for len(stack) != 0 && nums[stack[len(stack)-1]] >= nums[i] {
            stack = stack[:len(stack)-1]
        }
        if len(stack) == 0 {
            nsl[i] = -1
        } else {
            nsl[i] = stack[len(stack)-1]
        }
        stack = append(stack, i)
    }
    return nsl
}
