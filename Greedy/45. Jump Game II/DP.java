class Solution {
    public int jump(int[] nums) {
        int n = nums.length;
        int[][] dp = new int[n][n];
        for (int[] t : dp) {
            Arrays.fill(t, -1);
        }
        return solve(0, 0, nums, n, dp);
    }

    int solve(int i, int jump, int[] nums, int n, int[][] dp) {
        if (i >= n-1) {
            return jump;
        }

        if (dp[i][jump] != -1)
            return dp[i][jump];
        
        int min = Integer.MAX_VALUE;
        for (int idx = 1; idx <= nums[i]; idx++) {
            min = Math.min(min, solve(i + idx, jump + 1, nums, n, dp));
        }

        return dp[i][jump] = min;
    } 
}
