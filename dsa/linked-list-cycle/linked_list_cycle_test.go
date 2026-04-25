package linked_list_cycle

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHasCycleCase0(t *testing.T) {
	// Given

	nodeFour := &ListNode{Val: -4, Next: nil}
	nodeThree := &ListNode{Val: 0, Next: nodeFour}
	nodeTwo := &ListNode{Val: 2, Next: nodeThree}
	nodeOne := &ListNode{Val: 3, Next: nodeTwo}

	// head = [3,2,0,-4], pos = 1, There is a cycle in the linked list, where the tail connects to the 1st node (0-indexed).
	nodeFour.Next = nodeOne

	// When
	result := HasCycle(nodeOne)

	// Then
	assert.True(t, result)
}

func TestHasCycleCase1(t *testing.T) {
	// Given
	nodeTwo := &ListNode{Val: 2, Next: nil}
	nodeOne := &ListNode{Val: 1, Next: nodeTwo}

	// head = [1,2], pos = 0, There is a cycle in the linked list, where the tail connects to the 0th node.
	nodeTwo.Next = nodeOne

	// When
	result := HasCycle(nodeOne)

	// Then
	assert.True(t, result)
}

func TestHasCycleCase2(t *testing.T) {
	// Given
	nodeOne := &ListNode{Val: 1, Next: nil}
	// head = [1], pos = -1, There is no cycle in the linked list.

	// When
	result := HasCycle(nodeOne)

	// Then
	assert.False(t, result)
}

func TestHasCycleCase3(t *testing.T) {
	// When
	result := HasCycle(nil)

	// Then
	assert.False(t, result)
}
