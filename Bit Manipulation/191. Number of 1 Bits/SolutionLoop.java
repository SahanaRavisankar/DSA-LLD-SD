class Solution {
    public int hammingWeight(int n) {
        int one = 0;
        while (n > 0) {
            one += n % 2;
            n /= 2;
        }
        return one;
    }
}