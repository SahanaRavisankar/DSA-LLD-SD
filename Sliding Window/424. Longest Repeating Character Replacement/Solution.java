class Solution {
    public int characterReplacement(String s, int k) {
        Set<Character> set = new HashSet<>();
        for (char ch : s.toCharArray()) {
            set.add(ch);
        }

        int max = 0;

        for (char ch : set) {
            max = Math.max(max, solve(ch, s, s.length(), k));
        }

        return max;
    }

    public int solve(char ch, String s, int n, int k) {
        int max = 0;
        int k_ = 0;
        int l = 0, r = 0;
        for (; r < n; r++) {
            if (s.charAt(r) != ch) {
                k_++;
            }
            while (k_ > k) {
                if (s.charAt(l) != ch) {
                    k_--;
                }
                l++;
            }

            max = Math.max(max, r - l + 1);
        }

        return max;
    }
}
