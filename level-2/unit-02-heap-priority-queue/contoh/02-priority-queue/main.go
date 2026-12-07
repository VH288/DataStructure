package main

import (
	"container/heap"
	"fmt"
)

type task struct {
	ID       string
	Priority int
}

type taskQueue []task

func (q taskQueue) Len() int { return len(q) }

func (q taskQueue) Less(i, j int) bool {
	if q[i].Priority != q[j].Priority {
		return q[i].Priority < q[j].Priority
	}
	return q[i].ID < q[j].ID
}

func (q taskQueue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }

func (q *taskQueue) Push(x any) { *q = append(*q, x.(task)) }

func (q *taskQueue) Pop() any {
	last := len(*q) - 1
	value := (*q)[last]
	*q = (*q)[:last]
	return value
}

func main() {
	q := taskQueue{
		{ID: "arsip", Priority: 2},
		{ID: "laporan", Priority: 1},
	}
	heap.Init(&q)
	heap.Push(&q, task{ID: "cadangan", Priority: 1})

	result := make([]task, 0, q.Len())
	for q.Len() > 0 {
		result = append(result, heap.Pop(&q).(task))
	}
	fmt.Println(result)
}
