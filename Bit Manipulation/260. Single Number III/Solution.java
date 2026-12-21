class Solution {
    public int[] singleNumber(int[] nums) {
        int xor = 0;
        int set = 0;
        for (int num : nums)
            xor = num ^ xor;
        
        for (int i = 0; i < 64; i++) {
            int temp = 1 << i;
            if ((temp & xor) != 0) {
                set = i;
                break;
            }
        }

        int grp1 = 0, grp2 = 0;
        set = 1 << set;
        for (int num : nums) {
            if ((num & set) != 0) {
                grp1 = grp1 ^ num;
            } else {
                grp2 = grp2 ^ num;
            }
        }

        return new int[]{grp1, grp2};
    }
}
