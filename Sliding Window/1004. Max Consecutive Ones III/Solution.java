class Solution {
    public int longestOnes(int[] nums, int k) {
        int z = 0, l = 0, r = 0, n = nums.length, max = 0;

        for (; r < n; r++) {
            if (nums[r] == 0) {
                z++;
            }

            while (z > k) {
                if (nums[l] == 0)
                    z--;
                l++;
            }

            max = Math.max(max, r - l + 1);
        }

        return max;
    }
}
