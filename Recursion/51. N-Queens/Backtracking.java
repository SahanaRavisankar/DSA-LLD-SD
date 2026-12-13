class Solution {
    public List<List<String>> solveNQueens(int n) {
        List<List<String>> res = new ArrayList<>();

        if (n == 1) {
            List<String> list = new ArrayList<>();
            list.add("Q");
            res.add(list);
            return res;
        }

        char[][] board = new char[n][n];
        for (char[] ch : board)
            Arrays.fill(ch, '.');

        if (n == 2 || n == 3) {
            return res;
        }
        
        solve(board, 0, res, n);
        return res;
    }

    List<String> getBoard(char[][] board) {
        List<String> list = new ArrayList<>();
        for (char[] ch : board) {
            list.add(new String(ch));
        }
        return list;
    }

    void solve(char[][] board, int row, List<List<String>> res, int n) {
        if (row == n) {
            List<String> list = getBoard(board);
            res.add(new ArrayList<>(list));
            return;
        }

        for (int col = 0; col < n; col++) {
            if (isValid(board, row, col, n)) {
                board[row][col] = 'Q';
                solve(board, row + 1, res, n);
                board[row][col] = '.';
            }
        }
    }

    boolean isValid(char[][] board, int row, int col, int n) {
        for (int i = row - 1; i >= 0; i--) {
            if (board[i][col] == 'Q')
                return false;
        }

        for (int i = row - 1, j = col + 1; i >= 0 && j < n; i--, j++) {
            if (board[i][j] == 'Q')
                return false;
        }
       
        for (int i = row - 1, j = col - 1; i >= 0 && j >= 0; i--, j--) {
            if (board[i][j] == 'Q')
                return false;
        }

        return true;
    }
}
