class Solution {
    public int numberOfSubarrays(int[] nums, int k) {
        int j = 0, i = 0, n = nums.length, sum = 0;
        int zero = 0, count = 0;

        while (j < n) {
            sum += nums[j] % 2;
            while (i < j && (nums[i] % 2 == 0 || sum > k)) {
                if (nums[i] % 2 == 0) {
                    zero++;
                } else {
                    zero = 0;
                }
                sum -= nums[i] % 2;
                i++;
            }
            
            if (sum == k) {
                count += 1 + zero;
            }
            j++;
        }

        return count;
    }
}
