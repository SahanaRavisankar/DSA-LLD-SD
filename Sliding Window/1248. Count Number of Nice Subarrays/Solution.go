func numberOfSubarrays(nums []int, k int) int {
    i, j, sum, n := 0, 0, 0, len(nums)
    count := 0
    zero := 0

    for j < n {
        sum += nums[j] % 2
        for i < j && (sum > k || nums[i] % 2 == 0) {
            if nums[i] % 2 == 0 {
                zero++
            } else {
                zero = 0
            }
            sum -= nums[i] % 2
            i++
        }

        if sum == k {
            count += 1 + zero
        }
        j++
    }

    return count
}
