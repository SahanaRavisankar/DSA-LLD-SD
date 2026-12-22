func numSubarraysWithSum(nums []int, goal int) int {
    i, j, sum, n := 0, 0, 0, len(nums)
    count := 0
    zero := 0

    for j < n {
        sum += nums[j]
        for i < j && (sum > goal || nums[i] == 0) {
            if nums[i] == 0 {
                zero++
            } else {
                zero = 0
            }
            sum -= nums[i]
            i++
        }

        if sum == goal {
            count += 1 + zero
        }
        j++
    }

    return count
}
