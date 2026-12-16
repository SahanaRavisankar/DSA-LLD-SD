class Solution {
    public boolean checkValidString(String s) {
        int n = s.length();
        Deque<Integer> star = new ArrayDeque<>();
        Stack<Integer> stk = new Stack<>();

        for (int i = 0; i < n; i++) {
            if (s.charAt(i) == '(') {
                stk.push(i);
            } else if (s.charAt(i) == '*') {
                star.addLast(i);
            } else {
                if (stk.isEmpty()) {
                    if (star.isEmpty()) {
                        return false;
                    }
                    star.pollFirst();
                } else {
                    stk.pop();
                }
            }
        }

        while (!star.isEmpty() && !stk.isEmpty() && star.peekLast() > stk.peek()) {
            stk.pop();
            star.pollLast();
        }

        return stk.isEmpty();
    }
}
