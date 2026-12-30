class StockSpanner {

    Stack<int[]> stack;

    public StockSpanner() {
        stack = new Stack<>();
    }
    
    public int next(int price) {
        int nxt = 1;
        while (!stack.isEmpty() && stack.peek()[0] <= price) {
            nxt += stack.pop()[1];
        }
        stack.add(new int[]{price, nxt});
        return nxt;
    }
}

/**
 * Your StockSpanner object will be instantiated and called as such:
 * StockSpanner obj = new StockSpanner();
 * int param_1 = obj.next(price);
 */