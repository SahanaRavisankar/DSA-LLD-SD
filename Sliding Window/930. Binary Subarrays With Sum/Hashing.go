func numSubarraysWithSum(nums []int, goal int) int {
    n := len(nums)
    res := 0
    count := make(map[int]int)
    
    prefix := make([]int, n)
    prefix[0] = nums[0]
    for i := 1; i < n; i++ {
        prefix[i] = prefix[i - 1] + nums[i]
    }
    count[0] = 1

    for _, num := range prefix {
        if count[num - goal] > 0 {
            res += count[num - goal]
        }
        count[num]++
    }

    return res
}
