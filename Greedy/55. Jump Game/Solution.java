class Solution {
    public boolean canJump(int[] nums) {
        int n = nums.length;
        int i = 1;
        int max = nums[0];

        while (i < n && max >= i) {
            max = Math.max(max, nums[i] + i);
            i++;
        }

        return max >= n - 1;
    }
}
