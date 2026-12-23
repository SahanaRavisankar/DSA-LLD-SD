func nextGreaterElement(nums1 []int, nums2 []int) []int {
    var stack []int
    n2 := len(nums2)
    maps := make(map[int]int)

    for i := n2-1; i >= 0; i-- {
        for len(stack) != 0 && nums2[stack[len(stack) - 1]] < nums2[i] {
            stack = stack[:len(stack)-1]
        }
        if len(stack) == 0 {
            maps[nums2[i]] = -1
        } else {
            maps[nums2[i]] = nums2[stack[len(stack) - 1]]
        }
        stack = append(stack, i)
    }

    n1 := len(nums1)
    res := make([]int, n1)
    for i := 0; i < n1; i++ {
        res[i] = maps[nums1[i]]
    }

    return res
}
