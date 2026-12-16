class Solution {
    public boolean isPowerOfTwo(int n) {
        return hammingWeight(n) == 1;
    }

    int hammingWeight(int n) {
        int one = 0;
        while (n > 0) {
            one += n % 2;
            n /= 2;
        }
        return one;
    }
}