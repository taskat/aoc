package pq

import "container/heap"

type queue []PQItem

func (q queue) Len() int {
	return len(q)
}

func (q queue) Less(i, j int) bool {
	return q[i].Prio() < q[j].Prio()
}

func (q queue) Swap(i, j int) {
	q[i], q[j] = q[j], q[i]
}

func (q *queue) Push(x any) {
	*q = append(*q, x.(PQItem))
}

func (q *queue) Pop() any {
	old := *q
	last := old[len(old)-1]
	*q = old[:len(old)-1]
	return last
}

type PQItem interface {
	Prio() int
}

type PriorityQueue[ITEM PQItem] struct {
	q queue
}

func New[ITEM PQItem]() PriorityQueue[ITEM] {
	pq := PriorityQueue[ITEM]{q: make(queue, 0)}
	heap.Init(&pq.q)
	return pq
}

func (pq PriorityQueue[ITEM]) Len() int {
	return len(pq.q)
}

func (pq *PriorityQueue[ITEM]) Pop() ITEM {
	item := heap.Pop(&pq.q)
	var typedItem ITEM
	var ok bool
	if typedItem, ok = item.(ITEM); !ok {
		panic("priorityqueue contains invalid item")
	}
	return typedItem
}

func (pq *PriorityQueue[ITEM]) Push(newItem ITEM) {
	heap.Push(&pq.q, newItem)
}
