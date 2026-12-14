func solveSudoku(board [][]byte)  {
    solve(board)
}

func solve(board [][]byte) bool {
    for i := 0; i < 9; i++ {
        for j:= 0; j < 9; j++ {
            if board[i][j] == '.' {
                for ch := '1'; ch <= '9'; ch++ {
                    if valid(board, i, j, byte(ch)) {
                        board[i][j] = byte(ch)
                        if (solve(board)) {
                            return true
                        }
                        board[i][j] = '.'
                    }
                }
                return false
            }
        }
    }
    return true
}

func valid(board [][]byte, row, col int, d byte) bool {
    for i := 0; i < 9; i++ {
        if board[row][i] == d || board[i][col] == d {
            return false
        }
    }

    i_ := (row / 3) * 3
    j_ := (col / 3) * 3
    for k := 0; k < 3; k++ {
        for l := 0; l < 3; l++ {
            if board[i_ + k][j_ + l] == d {
                return false
            }
        }
    }

    return true
}
