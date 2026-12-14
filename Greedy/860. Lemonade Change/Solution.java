class Solution {
    public boolean lemonadeChange(int[] bills) {
        int[] count = new int[2];

        for (int n : bills) {
            if (n == 5) {
                count[0]++;
            } else if (n == 10) {
                if (count[0] == 0)
                    return false;
                count[1]++;
                count[0]--;
            } else {
                if (count[0] > 0 && count[1] > 0) {
                    count[0] -= 1;
                    count[1] -= 1;
                } else if (count[0] > 2) {
                    count[0] -= 3;
                } else {
                    return false;
                }
            }
        }

        return true;
    }
}
