type LinkedList struct {
	head *Node
	tail *Node
}

type Node struct {
	value int
	next *Node
}

func NewLinkedList() *LinkedList {
	return &LinkedList {}
}

func NewNode() *Node {
	return &Node{}
}

func (ll *LinkedList) Get(index int) int {
	if index < 0 {
		return - 1
	}
	i := 0
	for curr := ll.head; curr != nil; curr = curr.next {
		if i == index {
			return curr.value
		}
		i++
	}
	return -1
}

func (ll *LinkedList) InsertHead(val int) {
	newHead := NewNode()
	newHead.value = val
	newHead.next = ll.head
	ll.head = newHead
	if ll.tail == nil{
		ll.tail = newHead
	}
}

func (ll *LinkedList) InsertTail(val int) {	
	newTail := NewNode()
	newTail.value = val
	if ll.head == nil {
		ll.head = newTail
		ll.tail = newTail
	}
	ll.tail.next = newTail
	ll.tail = newTail
}

func (ll *LinkedList) Remove(index int) bool {
	if ll.head == nil{
		return false
	}
	// remove head
	if index == 0 {
		ll.head = ll.head.next
		if ll.head == nil {
			ll.tail = nil
		}
		return true
	}
	// previous node of the need to remove nove
	curr := ll.head
	for i := 0; curr != nil && i < index - 1; i++ {
		curr = curr.next
	}
	if curr == nil || curr.next == nil {
		return false
	}

	if curr.next == ll.tail{
		ll.tail = curr
	}

	curr.next = curr.next.next
	return true
}

func (ll *LinkedList) GetValues() []int {
	if ll.head == nil {
		return []int{}
	}
	result := []int{}
	for curr := ll.head; curr != nil; curr = curr.next{
		result = append(result, curr.value)
	}
	return result
}
