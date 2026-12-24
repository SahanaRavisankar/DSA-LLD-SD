class Solution {
    public String removeKdigits(String nums, int k) {
        Stack<Character> stk = new Stack<>();
        int n = nums.length();

        for (int i = 0; i < n; i++) {
            while (!stk.isEmpty() && (stk.peek() - '0') > (nums.charAt(i) - '0') && k > 0) {
                stk.pop();
                k--;
            }
            stk.add(nums.charAt(i));
        }

        while (k > 0) {
            stk.pop();
            k--;
        }

        StringBuilder str = new StringBuilder();
        while(!stk.isEmpty()) {
            str.insert(0, stk.pop());
        }
        int i = 0;
        n = str.length();
        while (i < n && str.charAt(i) == '0')
            i++;
        
        if (i == n) {
            return "0";
        }
        
        return str.toString().substring(i);
    }
}
