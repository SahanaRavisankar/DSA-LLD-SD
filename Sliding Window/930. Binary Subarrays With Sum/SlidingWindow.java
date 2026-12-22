class Solution {
    public int numSubarraysWithSum(int[] nums, int goal) {
        int j = 0, i = 0, n = nums.length, sum = 0;
        int zero = 0, count = 0;

        while (j < n) {
            sum += nums[j];
            while (i < j && (nums[i] == 0 || sum > goal)) {
                if (nums[i] == 0) {
                    zero++;
                } else {
                    zero = 0;
                }
                sum -= nums[i];
                i++;
            }
            
            if (sum == goal) {
                count += 1 + zero;
            }
            j++;
        }

        return count;
    }
}
