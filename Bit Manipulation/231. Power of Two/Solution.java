class Solution {
    public boolean isPowerOfTwo(int n) {
        int one = 0, i = 0, a = 1;
        while (n > 0) {
            one += (n & a) == 1 ? 1 : 0;
            if (one > 1)
                return false;
            n = n >> 1;
        }
        return one == 1;
    }
}