class Solution {
    public int secondHighest(String s) {
        int highest = -1;
        int second = -1;

        for (char ch: s.toCharArray()) {
            if (Character.isDigit(ch)) {
                if (ch - '0' > highest) {
                    second = highest;
                    highest = ch - '0';
                } else if (ch - '0' > second && ch - '0' < highest) {
                    second = ch - '0';
                }
            }
        }

        return second;
    }
}
