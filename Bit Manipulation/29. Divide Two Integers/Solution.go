func divide(a int, b int) int {
    if a == math.MinInt32 && b == -1 {
        return math.MaxInt32
    }
    x := int(math.Abs(float64(a)))
    y := int(math.Abs(float64(b)))
    res := 0

    for x - y >= 0 {
        temp := 0
        for x - (y << 1 << temp) >= 0 {
            temp++
        }
        res += 1 << temp
        x -= y << temp
    }

    if (a >= 0 && b >= 0) || (a <= 0 && b <= 0) {
        return res
    }
    return -res
}
