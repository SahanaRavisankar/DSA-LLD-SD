func solveNQueens(n int) [][]string {
    var res [][]string
    if n == 1 {
        res = append(res, []string{"Q"})
        return res
    } else if n == 2 || n == 3 {
        return res
    }

    board := make([][]byte, n)
    for b := range board {
        board[b] = make([]byte, n)
        for col := range board[b] {
            board[b][col] = '.'
        }
    }

    solve(board, 0, &res, n)
    return res
}

func getList(board [][]byte) []string {
    list := make([]string, len(board))
    for i, row := range board {
        list[i] = string(row)
    }
    return list
}

func solve(board [][]byte, row int, res* [][]string, n int) {
    if row == n {
        list := getList(board)
        *res = append(*res, list)
        return;
    }

    for col := 0; col < n; col++ {
        if isValid(board, row, col, n) {
            board[row][col] = 'Q'
            solve(board, row + 1, res, n)
            board[row][col] = '.'
        }
    }
}

func isValid(board [][]byte, row, col, n int) bool {
    for i := row - 1; i >= 0; i-- {
        if board[i][col] == 'Q' {
            return false
        }
    }

    for i, j := row - 1, col + 1; i >= 0 && j < n; i, j = i-1, j+1 {
        if board[i][j] == 'Q' {
            return false
        }
    }

    for i, j := row - 1, col - 1; i >= 0 && j >= 0; i, j = i-1, j-1 {
        if board[i][j] == 'Q' {
            return false
        }
    }

    return true
}
