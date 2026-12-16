class Solution {
    public int maxScore(int[] nums, int k) {
        int max = 0;
        int sum = 0;
        int cnt = 0;
        int n = nums.length;
        int i = n - k;

        for (int t = 0; t <= k; t++) {
            while (cnt < k) {
                sum += nums[i];
                i = (i + 1) % n;
                cnt++;
            }
            max = Math.max(max, sum);
            sum -= nums[(n - k + t) % n];
            cnt--;
        }
        
        return max;
    }
}
