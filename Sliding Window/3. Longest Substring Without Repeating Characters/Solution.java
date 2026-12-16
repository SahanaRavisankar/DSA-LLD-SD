class Solution {
    public int lengthOfLongestSubstring(String s) {
        int i = 0, j = 0;
        int n = s.length();
        if (n == 0 || n == 1) {
            return n;
        }
        int[] count = new int[128];
        int max = 1;

        while (j < n) {
            while (j < n && count[s.charAt(j)]==0) {
                count[s.charAt(j)]++;
                max = Math.max(max, j-i+1);
                j++;
            }
            if (j < n && count[s.charAt(j)] == 1) {
                while (count[s.charAt(j)] == 1 && i < j) {
                    count[s.charAt(i)]--;
                    i++;
                }
            }
        }

        return max;
    }
}
