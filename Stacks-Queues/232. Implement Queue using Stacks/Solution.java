class MyQueue {

    Stack<Integer> input;
    Stack<Integer> output;
    int peek;

    public MyQueue() {
        input = new Stack<>();
        output = new Stack<>();
        peek = -1;
    }
    
    public void push(int x) {
        if (input.isEmpty()) {
            peek = x;
        }
        input.add(x);
    }
    
    public int pop() {
        if (output.isEmpty()) {
            while (!input.isEmpty()) {
                output.add(input.pop());
            }
        }
        return output.pop();
    }
    
    public int peek() {
        if (output.isEmpty()) {
            return peek;
        }
        return output.peek();
    }
    
    public boolean empty() {
        return output.isEmpty() && input.isEmpty();
    }
}

/**
 * Your MyQueue object will be instantiated and called as such:
 * MyQueue obj = new MyQueue();
 * obj.push(x);
 * int param_2 = obj.pop();
 * int param_3 = obj.peek();
 * boolean param_4 = obj.empty();
 */