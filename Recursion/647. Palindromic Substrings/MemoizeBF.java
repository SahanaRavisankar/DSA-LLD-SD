class Solution {
    public int countSubstrings(String s) {
        int count = 0;
        int n = s.length();
        int[][] dp = new int[n][n];
        for (int[] t : dp) {
            Arrays.fill(t, -1);
        }

        for (int i = 0; i < n; i++) {
            for (int j = i; j < n; j++) {
                if (check(i, j, s, dp))
                    count++;
            }
        }

        return count;
    }

    boolean check(int i, int j, String s, int[][] dp) {
        if (i >= j) {
            dp[i][j] = 1;
            return true;
        }
        
        if (dp[i][j] != -1)
            return dp[i][j] == 0 ? false : true;

        if (s.charAt(i) == s.charAt(j)) {
            return check(i + 1, j - 1, s, dp);
        }

        dp[i][j] = -1;
        return false;
    }
}
