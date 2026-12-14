func isValidSudoku(board [][]byte) bool {
    set := make(map[string]struct{})
    for r := 0; r < 9; r++ {
        for c := 0; c < 9; c++ {
            if board[r][c] == '.' {
                continue
            }

            s1 := string(board[r][c]) + " i=" + string(r)
            s2 := string(board[r][c]) + " j=" + string(c)
            s3 := string(board[r][c]) + " " + string(r/3) + "," + string(c/3)

            _, ok1 := set[s1]
            _, ok2 := set[s2]
            _, ok3 := set[s3]
            if ok1 || ok2 || ok3 {
                return false
            }

            set[s1] = struct{}{}
            set[s2] = struct{}{}
            set[s3] = struct{}{}
        }
    }
   
    return true
}
