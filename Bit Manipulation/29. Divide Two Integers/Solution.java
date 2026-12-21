class Solution {
    public int divide(int a, int b) {
        if (a == Integer.MIN_VALUE && b == -1) {
            return Integer.MAX_VALUE;
        }
        int x = Math.abs(a);
        int y = Math.abs(b);
        int res = 0;

        while (x - y >= 0) {
            int temp = 0;
            while (x - (y << 1 << temp) >= 0) {
                temp++;
            }
            res += 1 << temp;
            x -= y << temp;
        }

        if (a >= 0 == b >= 0) {
            return res;
        }
        return -res;
    }
}
