func subarraysWithKDistinct(nums []int, k int) int {
    return getMinKsubarr(nums, k) - getMinKsubarr(nums, k - 1);
}

func getMinKsubarr(nums []int, k int) int {
    if k == 0 {
        return 0;
    }

    count := make(map[int]int)
    i,j,res := 0,0,0
    n := len(nums)

    for j < n {
        count[nums[j]]++
        for i<j && len(count) > k {
            count[nums[i]]--
            if count[nums[i]] == 0 {
                delete(count, nums[i])
            }
            i++
        }

        if len(count) <= k {
            res += j - i + 1
        }
        j++
    }

    return res
}
