func isValidSudoku(board [][]byte) bool {
    for r := 0; r < 9; r++ {
        set := make(map[byte]struct{})
        for c := 0; c < 9; c++ {
            if board[r][c] == '.' {
                continue
            }

            if _, ok := set[board[r][c]]; ok {
                return false
            }

            set[board[r][c]] = struct{}{}
        }
    }

    for c := 0; c < 9; c++ {
        set := make(map[byte]struct{})
        for r := 0; r < 9; r++ {
            if board[r][c] == '.' {
                continue
            }

            if _, ok := set[board[r][c]]; ok {
                return false
            }

            set[board[r][c]] = struct{}{}
        }
    }

    for sr := 0; sr < 9; sr += 3 {
        er := sr + 2
        for sc := 0; sc < 9; sc += 3 {
            ec := sc + 2
            if !traverse(board, sr, er, sc, ec) {
                return false
            }
        }
    }

    return true
}

func traverse(board [][]byte, sr, er, sc, ec int) bool {
    set := make(map[byte]struct{})
    for i := sr; i <= er; i++ {
        for j := sc; j <= ec; j++ {
            if board[i][j] == '.' {
                continue
            }

            if _, ok := set[board[i][j]]; ok {
                return false;
            }

            set[board[i][j]] = struct{}{}
        }
    }
    return true
}
