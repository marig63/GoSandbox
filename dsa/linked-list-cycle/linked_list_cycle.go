package linked_list_cycle

type ListNode struct {
	Val  int
	Next *ListNode
}

func HasCycle(head *ListNode) bool {
	return hasCycle(head)
}

func hasCycle(head *ListNode) bool {

	if head == nil {
		return false
	}

	visitedMap := make(map[*ListNode]bool)

	for head.Next != nil {
		if visitedMap[head.Next] {
			return true
		}

		visitedMap[head.Next] = true
		head = head.Next
	}

	return false
}
