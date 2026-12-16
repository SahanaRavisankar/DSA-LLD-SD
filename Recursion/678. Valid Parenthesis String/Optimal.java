class Solution {
    public boolean checkValidString(String s) {
        int open = 0, close = 0;
        int n = s.length();

        for (int i = 0; i < n; i++) {
            if (s.charAt(i) == '(' || s.charAt(i) == '*')
                open++;
            else if (s.charAt(i) == ')')
                open--;
            if (open < 0)
                return false;

            if (s.charAt(n - 1 - i) == ')' || s.charAt(n - 1 - i) == '*')
                close++;
            else if (s.charAt(n - 1 - i) == '(')
                close--;
            if (close < 0)
                return false;
        }

        return true;
    }
}
