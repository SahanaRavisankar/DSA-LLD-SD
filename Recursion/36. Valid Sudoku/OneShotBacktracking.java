class Solution {
    public boolean isValidSudoku(char[][] board) {
        Set<String> set = new HashSet<>();
        for (int r = 0; r < 9; r++) {
            for (int c = 0; c < 9; c++) {
                if (board[r][c] == '.')
                    continue;
                String s1 = board[r][c] + " at i=" + String.valueOf(r);
                String s2 = board[r][c] + " at j=" + String.valueOf(c);
                String s3 = board[r][c] + " at " + String.valueOf(r/3) + "," + String.valueOf(c/3);
                if (set.contains(s1) || set.contains(s2) || set.contains(s3))
                    return false;
                set.add(s1);
                set.add(s2);
                set.add(s3);
            }
        }

        return true;
    }

}
