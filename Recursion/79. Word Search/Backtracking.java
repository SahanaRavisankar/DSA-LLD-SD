class Solution {
    int[][] direction = new int[][]{{-1, 0}, {1, 0}, {0, -1}, {0, 1}};

    public boolean exist(char[][] board, String word) {

        for (int i = 0; i < board.length; i++) {
            for (int j = 0; j < board[0].length; j++) {
                char temp = board[i][j];
                board[i][j] = '0';

                if (solve(board, word, "" + temp, word.length(), i, j)) {
                    return true;
                }

                board[i][j] = temp;
            }
        }

        return false;
        
    }

    boolean solve(char[][] board, String word, String curr, int n, int i, int j) {
        if (curr.length() == n) {
            return curr.equals(word);
        }

        if (curr.length() > 0 && word.charAt(curr.length() - 1) != curr.charAt(curr.length() - 1))
            return false;

        for (int[] dir : direction) {
            int i_ = i + dir[0];
            int j_ = j + dir[1];

            if (i_ >= 0 && j_ >= 0 && i_ < board.length && j_ < board[0].length && board[i_][j_] != '0') {
                char temp = board[i_][j_];
                curr += board[i_][j_];
                board[i_][j_] = '0';
                boolean t = solve(board, word, curr, n, i_, j_);
                curr = curr.substring(0, curr.length() - 1);
                board[i_][j_] = temp;
                if (t)
                    return true;
            }
        }

        return false;
    }
}
