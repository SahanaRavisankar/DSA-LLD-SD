class MyStack {

    Queue<Integer> que;
    int top;

    public MyStack() {
        que = new LinkedList<>();
        int top = 0;
    }
    
    public void push(int x) {
        int k = que.size();
        que.add(x);
        top = x;
        while (k-- > 0) {
            que.add(que.poll());
        }
    }
    
    public int pop() {
        int res = que.poll();
        if (que.size() > 0) {
            top = que.peek();
        }
        return res;
    }
    
    public int top() {
        return top;
    }
    
    public boolean empty() {
        return que.isEmpty();
    }
}
