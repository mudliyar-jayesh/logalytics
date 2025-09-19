package main

type Node struct {
	PropName string
	Count    int
}

type MinHeap struct {
	items []*Node
}

func NewMinHeap() *MinHeap {
	return &MinHeap{
		items: make([]*Node, 0),
	}
}

func (h *MinHeap) Push(item *Node) {
	h.items = append(h.items, item)
	h.bubbleUp()
}

func (h *MinHeap) bubbleUp() {
	index := len(h.items) - 1
	for {
		parentIndex := (index - 1) / 2

		if index == 0 || h.items[parentIndex].Count <= h.items[index].Count {
			break
		}

		h.items[index], h.items[parentIndex] = h.items[parentIndex], h.items[index]
		index = parentIndex
	}
}

func (h *MinHeap) Pop() *Node {
	if len(h.items) == 0 {
		return nil
	}

	n := len(h.items) - 1
	h.items[0], h.items[n] = h.items[n], h.items[0]

	item := h.items[n]
	h.items = h.items[:n]

	h.bubbleDown()

	return item

}

func (h *MinHeap) bubbleDown() {
	index := 0
	for {
		leftChildIndex := 2*index + 1
		rightChildIndex := 2*index + 2
		smallest := index

		if leftChildIndex < len(h.items) && h.items[leftChildIndex].Count < h.items[smallest].Count {
			smallest = leftChildIndex
		}

		if rightChildIndex < len(h.items) && h.items[rightChildIndex].Count < h.items[smallest].Count {
			smallest = rightChildIndex
		}

		if smallest == index {
			break
		}

		h.items[index], h.items[smallest] = h.items[smallest], h.items[index]
		index = smallest
	}
}

func (h *MinHeap) Len() int {
	return len(h.items)
}

