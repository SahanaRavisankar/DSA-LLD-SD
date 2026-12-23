type MyStack struct {
    que []int
    top int
}


func Constructor() MyStack {
    return MyStack {
        que: []int{},
        top: 0,
    }
}


func (this *MyStack) Push(x int)  {
    this.top = x
    k := len(this.que)
    this.que = append(this.que, x)

    for k > 0 {
        this.que = append(this.que, this.que[0])
        this.que = this.que[1:]
        k--
    }
}


func (this *MyStack) Pop() int {
    pop := this.que[0]
    this.que = this.que[1:]
    if len(this.que) != 0 {
        this.top = this.que[0]
    }
    return pop
}


func (this *MyStack) Top() int {
    return this.top
}


func (this *MyStack) Empty() bool {
    return len(this.que) == 0
}
