type MyQueue struct {
    input []int
    output []int
    peek int
}


func Constructor() MyQueue {
    return MyQueue {
        input: []int{},
        output: []int{},
        peek: -1,
    }
}


func (this *MyQueue) Push(x int)  {
    if len(this.input) == 0 {
        this.peek = x
    }
    this.input = append(this.input, x)
}


func (this *MyQueue) Pop() int {
    if len(this.output) == 0 {
        for len(this.input) > 0 {
            this.output = append(this.output, this.input[len(this.input) - 1])
            this.input = this.input[:len(this.input) - 1]
        }
    }
    val := this.output[len(this.output) - 1]
    this.output = this.output[:len(this.output) - 1]
    return val;
}


func (this *MyQueue) Peek() int {
    if len(this.output) == 0 {
        return this.peek
    }
    return this.output[len(this.output) - 1]
}


func (this *MyQueue) Empty() bool {
    return len(this.output) == 0 && len(this.input) == 0
}

/**
 * Your MyQueue object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(x);
 * param_2 := obj.Pop();
 * param_3 := obj.Peek();
 * param_4 := obj.Empty();
 */