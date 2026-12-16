class Solution {
    public int hammingWeight(int n) {
        int one = 0, i = 0, a = 1;
        while (n > 0) {
            one += (n & a) == 1 ? 1 : 0;
            n = n >> 1;
        }
        return one;
    }
}