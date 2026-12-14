func lemonadeChange(bills []int) bool {
    five := 0
    ten := 0

    for _, n := range bills {
        if n == 5 {
            five++
        } else if n == 10 {
            ten++;
            if five == 0 {
                return false
            }
            five--;
        } else {
            if ten > 0 && five > 0 {
                five--
                ten--
            } else if five > 2 {
                five -= 3
            } else {
                return false
            }
        }
    }

    return true
}
