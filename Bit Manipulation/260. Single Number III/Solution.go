func singleNumber(nums []int) []int {
    xor := 0
    for _, num := range nums {
        xor = xor ^ num
    }
    set := 0
    for i := 0; i < 64; i++ {
        temp := 1 << i
        if temp & xor != 0 {
            set = i
            break
        }
    }

    grp1, grp2 := 0, 0
    set = 1 << set
    for _, num := range nums {
        if num & set != 0 {
            grp1 = grp1 ^ num
        } else {
            grp2 = grp2 ^ num
        }
    }

    return []int {grp1, grp2}
}
