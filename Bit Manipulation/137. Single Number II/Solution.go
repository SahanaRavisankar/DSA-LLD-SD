func singleNumber(nums []int) int {
    res := 0

    for k := 0; k < 64; k++ {
        temp := 1 << k
        cnt := 0

        for i := 0; i < len(nums); i++ {
            if (nums[i] & temp) != 0 {
                cnt++
            }
        }

        if cnt % 3 == 1 {
            res = res | temp
        }
    }

    return res
}
