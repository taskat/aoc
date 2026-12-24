package pq

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type testItem struct {
	prio int
}

func (t testItem) Prio() int {
	return t.prio
}

type fakeItem struct{}

func (fakeItem) Prio() int {
	return 0
}

func items(prios ...int) []testItem {
	result := make([]testItem, len(prios))
	for i, p := range prios {
		result[i] = testItem{prio: p}
	}
	return result
}

func TestNew(t *testing.T) {
	pq := New[testItem]()
	assert.Equal(t, 0, pq.q.Len())
}

func TestQueueLen(t *testing.T) {
	testCases := []struct {
		testName      string
		q             queue
		expectedValue int
	}{
		{"Empty queue", queue{}, 0},
		{"One item", queue{testItem{1}}, 1},
		{"Three items", queue{testItem{1}, testItem{2}, testItem{3}}, 3},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			assert.Equal(t, tc.expectedValue, tc.q.Len())
		})
	}
}

func TestQueueLess(t *testing.T) {
	testCases := []struct {
		testName      string
		q             queue
		i             int
		j             int
		expectedValue bool
	}{
		{"Lower prio is less", queue{testItem{1}, testItem{2}}, 0, 1, true},
		{"Higher prio is not less", queue{testItem{1}, testItem{2}}, 1, 0, false},
		{"Equal prio is not less", queue{testItem{2}, testItem{2}}, 0, 1, false},
		{"Negative prio is less", queue{testItem{-1}, testItem{0}}, 0, 1, true},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			assert.Equal(t, tc.expectedValue, tc.q.Less(tc.i, tc.j))
		})
	}
}

func TestQueueSwap(t *testing.T) {
	q := queue{testItem{1}, testItem{2}, testItem{3}}
	q.Swap(0, 2)
	assert.Equal(t, queue{testItem{3}, testItem{2}, testItem{1}}, q)
}

func TestQueuePush(t *testing.T) {
	testCases := []struct {
		testName      string
		q             queue
		pushed        testItem
		expectedQueue queue
	}{
		{"Push to empty", queue{}, testItem{1}, queue{testItem{1}}},
		{"Push appends at the end", queue{testItem{1}}, testItem{5}, queue{testItem{1}, testItem{5}}},
		{"Push lower prio still appends", queue{testItem{5}}, testItem{1}, queue{testItem{5}, testItem{1}}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			tc.q.Push(tc.pushed)
			assert.Equal(t, tc.expectedQueue, tc.q)
		})
	}
	// test for panic: pushed value must implement PQItem
	q := queue{}
	assert.Panics(t, func() { q.Push(5) })
}

func TestQueuePop(t *testing.T) {
	testCases := []struct {
		testName      string
		q             queue
		expectedItem  testItem
		expectedQueue queue
	}{
		{"Single item", queue{testItem{1}}, testItem{1}, queue{}},
		{"Removes last item", queue{testItem{1}, testItem{2}, testItem{3}}, testItem{3}, queue{testItem{1}, testItem{2}}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			actual := tc.q.Pop()
			assert.Equal(t, tc.expectedItem, actual)
			assert.Equal(t, tc.expectedQueue, tc.q)
		})
	}
	// test for panic: empty queue
	q := queue{}
	assert.Panics(t, func() { q.Pop() })
}

func TestPop(t *testing.T) {
	testCases := []struct {
		testName      string
		pushed        []testItem
		expectedPrios []int
	}{
		{"Single item", items(5), []int{5}},
		{"Already sorted", items(1, 2, 3), []int{1, 2, 3}},
		{"Reverse sorted", items(3, 2, 1), []int{1, 2, 3}},
		{"Unsorted", items(4, 1, 5, 2, 3), []int{1, 2, 3, 4, 5}},
		{"Negative and zero", items(2, -3, 0, -1), []int{-3, -1, 0, 2}},
		{"Duplicate prios", items(2, 1, 2, 1), []int{1, 1, 2, 2}},
		{"All equal prios", items(7, 7, 7), []int{7, 7, 7}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			pq := New[testItem]()
			for _, item := range tc.pushed {
				pq.Push(item)
			}
			actual := make([]int, 0, len(tc.pushed))
			for range tc.pushed {
				actual = append(actual, pq.Pop().Prio())
			}
			assert.Equal(t, tc.expectedPrios, actual)
			assert.Equal(t, 0, pq.q.Len())
		})
	}
	// test for panic: empty queue
	pq := New[testItem]()
	assert.Panics(t, func() { pq.Pop() })
	// test for panic: invalid type
	pq = New[testItem]()
	pq.q = append(pq.q, fakeItem{})
	assert.Panics(t, func() { pq.Pop() })
}

func TestPush(t *testing.T) {
	testCases := []struct {
		testName     string
		pushed       []testItem
		expectedLen  int
		expectedPrio int
	}{
		{"Single item", items(5), 1, 5},
		{"Ascending", items(1, 2, 3), 3, 1},
		{"Descending", items(3, 2, 1), 3, 1},
		{"Unsorted", items(4, 1, 5, 2, 3), 5, 1},
		{"Negative and zero", items(2, -3, 0, -1), 4, -3},
		{"Duplicate prios", items(2, 1, 2, 1), 4, 1},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			pq := New[testItem]()
			for _, item := range tc.pushed {
				pq.Push(item)
			}
			assert.Equal(t, tc.expectedLen, pq.q.Len())
			assert.Equal(t, tc.expectedPrio, pq.q[0].Prio())
		})
	}
}
