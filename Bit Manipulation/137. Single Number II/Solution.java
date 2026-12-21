class Solution {
    public int singleNumber(int[] nums) {
        int n = nums.length;
        int res = 0;

        for (int k = 0; k < 64; k++) {
            int temp = 1 << k;
            int cnt = 0;

            for (int num : nums) {
                if ((temp & num)!= 0)
                    cnt++;
            }

            if (cnt % 3 == 1) {
                res = res | temp;
            }
        }

        return res;
    }
}
