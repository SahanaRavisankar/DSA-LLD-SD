class Solution {
    public int minBitFlips(int start, int goal) {
        int count = start ^ goal;
        return getCount(count);
    }

    int getCount(int num) {
        int set = 0;
        while (num > 0) {
            set += num % 2;
            num /= 2;
        }
        return set;
    }
}
