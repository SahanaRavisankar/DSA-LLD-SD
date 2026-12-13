func exist(board [][]byte, word string) bool {
    direction := [][]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

    for i := 0; i < len(board); i++ {
        for j := 0; j < len(board[0]); j++ {
            temp := board[i][j]
            board[i][j] = '0'
            t := solve(board, word, "" + string(temp), i, j, direction)
            if t {
                return true
            }
            board[i][j] = temp
        }
    }
    return false
}

func solve(board [][]byte, word, curr string, i, j int, direction [][]int) bool {
    if len(curr) == len(word) {
        if word == curr {
            return true
        }
    }

    if len(curr) > 0 && curr[len(curr) - 1] != word[len(curr) - 1] {
        return false
    }

    for _, dir := range direction {
        i_ := dir[0] + i
        j_ := dir[1] + j

        if i_ >= 0 && i_ < len(board) && j_ >= 0 && j_ < len(board[0]) && board[i_][j_] != '0' {
            temp := board[i_][j_]
            board[i_][j_] = '0'
            t := solve(board, word, curr + string(temp), i_, j_, direction)
            board[i_][j_] = temp
            if t {
                return true
            }
        }
    }

    return false
}
