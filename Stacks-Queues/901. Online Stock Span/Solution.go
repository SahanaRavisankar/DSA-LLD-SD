type StockSpanner struct {
    stack [][2]int
}


func Constructor() StockSpanner {
    return StockSpanner {}
}


func (this *StockSpanner) Next(price int) int {
    nxt:=1
    for len(this.stack) != 0 && this.stack[len(this.stack)-1][0] <= price {
        nxt += this.stack[len(this.stack)-1][1]
        this.stack = this.stack[:len(this.stack)-1]
    }
    this.stack = append(this.stack, [2]int{price, nxt})
    return nxt
}


/**
 * Your StockSpanner object will be instantiated and called as such:
 * obj := Constructor();
 * param_1 := obj.Next(price);
 */