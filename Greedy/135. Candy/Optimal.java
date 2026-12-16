class Solution {
    public int candy(int[] nums) {
        int n = nums.length;
        int candy = n;
        int i = 1;

        while (i < n) {
            while (i < n && nums[i - 1] == nums[i]) {
                i++;
                continue;
            }

            int peak = 0;
            while (i < n && nums[i - 1] < nums[i]) {
                i++;
                peak++;
                candy += peak;
                if (i == n) {
                    return candy;
                }
            }

            int dip = 0;
            while (i < n && nums[i - 1] > nums[i]) {
                i++;
                dip++;
                candy += dip;
            }

            candy -= Math.min(dip, peak);
        }

        return candy;
    }
}
