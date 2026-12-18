class Solution {
    public int totalFruit(int[] nums) {
        int n1 = nums[0], n2 = nums[0], c1 = 0, c2 = 0, max = 0;
        int n = nums.length;
        int i = 0, j = 0;

        while (j < n) {
            if (nums[j] == n1) {
                c1++;
                j++;
            } else if (nums[j] == n2) {
                c2++;
                j++;
            } else if (c1 == 0) {
                n1 = nums[j];
                c1++;
                j++;
            } else if (c2 == 0) {
                n2 = nums[j];
                c2++;
                j++;
            } else if (n1 == nums[i]) {
                i++;
                c1--;
            } else if (n2 == nums[i]) {
                i++;
                c2--;
            }

            max = Math.max(c1 + c2, max);
        }

        return max;
    }
}
