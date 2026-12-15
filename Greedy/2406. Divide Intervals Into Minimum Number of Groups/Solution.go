import "container/heap"

type Heap []int

func (heap Heap) Len() int {
    return len(heap)
}

func (heap Heap) Less(i, j int) bool {
    return heap[i] < heap[j]
}

func (heap Heap) Swap(i, j int) {
    heap[i], heap[j] = heap[j], heap[i]
}

func (heap *Heap) Push(x interface{}) {
    *heap = append(*heap, x.(int))
}

func (heap *Heap) Pop() interface{} {
    prev := *heap
    n := len(*heap)
    pop := prev[n - 1]
    *heap = prev[:n-1]
    return pop
}

func minGroups(nums [][]int) int {
    sort.Slice(nums, func(i, j int) bool {
        return nums[i][0] < nums[j][0]
    })

    pq := &Heap{}
    heap.Init(pq)

    for _, num := range nums {
        if pq.Len() > 0 && num[0] > (*pq)[0] {
            heap.Pop(pq)
        }
        heap.Push(pq, num[1])
    }

    return pq.Len()
}
