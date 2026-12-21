class Solution {
    public int numberOfSubstrings(String s) {
        int i = 0, j = 0, count = 0, n = s.length();
        int a = 0, b = 0, c = 0;
        while (j < n) {
            if (s.charAt(j) == 'a')
                a++;
            else if (s.charAt(j) == 'b')
                b++;
            else
                c++;
            
            while (a > 0 && b > 0 && c > 0) {
                count += n - j;
                if (s.charAt(i) == 'a')
                    a--;
                else if (s.charAt(i) == 'b')
                    b--;
                else
                    c--;
                i++;
            }
            j++;
        }

        return count;
    }
}
