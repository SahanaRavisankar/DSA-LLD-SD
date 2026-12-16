class Solution {
    public boolean checkValidString(String s) {
        int[][] dp = new int[s.length()][s.length()];
        for (int[] t : dp)
            Arrays.fill(t, -1);
        return solve(s, 0, 0, dp);
    }

    boolean solve(String s, int i, int open, int[][] dp) {
        if (i == s.length()) {
            return open == 0;
        }

        if (dp[i][open] != -1)
            return dp[i][open] == 1;

        boolean valid = false;

        if (s.charAt(i) == '*') {
            valid |= solve(s, i + 1, open + 1, dp);
            if (open > 0) valid |= solve(s, i + 1, open - 1, dp);
            valid |= solve(s, i + 1, open, dp);
        } else if (s.charAt(i) == '(') {
            valid |= solve(s, i + 1, open + 1, dp);
        } else {
            if (open > 0) valid |= solve(s, i + 1, open - 1, dp);
        }

        dp[i][open] = valid ? 1 : 0;
        return valid;
    }
}

