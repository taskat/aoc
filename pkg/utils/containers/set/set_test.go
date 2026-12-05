package set

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFromSlice(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           []T
		expectedSet Set[T]
	}
	testCases := []testCase[int]{
		{"Empty slice", []int{}, New[int]()},
		{"Non-empty slice", []int{1, 2}, Set[int](map[int]struct{}{1: {}, 2: {}})},
		{"Duplicate elements", []int{1, 1}, Set[int](map[int]struct{}{1: {}})},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			s := FromSlice(tc.s)
			assert.Equal(t, tc.expectedSet, s)
		})
	}
}

func TestNew(t *testing.T) {
	s := New[int]()
	assert.Equal(t, Set[int](map[int]struct{}{}), s)
}

func TestAdd(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           Set[T]
		e           T
		expectedSet Set[T]
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), 1, Set[int](map[int]struct{}{1: {}})},
		{"Element not present", Set[int](map[int]struct{}{1: {}}), 2, Set[int](map[int]struct{}{1: {}, 2: {}})},
		{"Element present", Set[int](map[int]struct{}{1: {}}), 1, Set[int](map[int]struct{}{1: {}})},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			tc.s.Add(tc.e)
			assert.Equal(t, tc.expectedSet, tc.s)
		})
	}
}

func TestContains(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           Set[T]
		e           T
		expectedRes bool
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), 1, false},
		{"Element not present", Set[int](map[int]struct{}{1: {}}), 2, false},
		{"Element present", Set[int](map[int]struct{}{1: {}}), 1, true},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			res := tc.s.Contains(tc.e)
			assert.Equal(t, tc.expectedRes, res)
		})
	}
}

func TestDelete(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           Set[T]
		e           T
		expectedSet Set[T]
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), 1, New[int]()},
		{"Element not present", Set[int](map[int]struct{}{1: {}}), 2, Set[int](map[int]struct{}{1: {}})},
		{"Element present", Set[int](map[int]struct{}{1: {}}), 1, New[int]()},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			tc.s.Delete(tc.e)
			assert.Equal(t, tc.expectedSet, tc.s)
		})
	}
}

func TestDeleteIf(t *testing.T) {
	type testCase[T comparable] struct {
		testName      string
		s             Set[T]
		f             func(T) bool
		expectedSet   Set[T]
		expectedCount int
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), func(e int) bool { return e%2 == 0 }, New[int](), 0},
		{"Non-empty set", Set[int](map[int]struct{}{1: {}, 2: {}, 3: {}}), func(e int) bool { return e%2 == 0 }, Set[int](map[int]struct{}{1: {}, 3: {}}), 1},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			count := tc.s.DeleteIf(tc.f)
			assert.ElementsMatch(t, tc.expectedSet.ToSlice(), tc.s.ToSlice())
			assert.Equal(t, tc.expectedCount, count)
		})
	}
}

func TestFilter(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           Set[T]
		f           func(T) bool
		expectedSet Set[T]
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), func(e int) bool { return e%2 == 0 }, New[int]()},
		{"Non-empty set", Set[int](map[int]struct{}{1: {}, 2: {}, 3: {}}), func(e int) bool { return e%2 == 0 }, Set[int](map[int]struct{}{2: {}})},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			filteredSet := Filter(tc.s, tc.f)
			assert.ElementsMatch(t, tc.expectedSet.ToSlice(), filteredSet.ToSlice())
		})
	}
}

func TestIntersection(t *testing.T) {
	type testcase[T comparable] struct {
		testName             string
		set                  Set[T]
		otherSet             Set[T]
		expectedIntersection Set[T]
	}
	testCases := []testcase[int]{
		{"empty sets", Set[int]{}, Set[int]{}, Set[int]{}},
		{"set is empty", Set[int]{}, Set[int]{1: struct{}{}}, Set[int]{}},
		{"other is empty", Set[int]{1: struct{}{}}, Set[int]{}, Set[int]{}},
		{"no intersection", Set[int]{1: struct{}{}}, Set[int]{2: struct{}{}}, Set[int]{}},
		{"has intersection", Set[int]{1: struct{}{}, 2: struct{}{}}, Set[int]{2: struct{}{}, 3: struct{}{}}, Set[int]{2: struct{}{}}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			actualIntersection := tc.set.Intersect(tc.otherSet)
			assert.ElementsMatch(t, tc.expectedIntersection.ToSlice(), actualIntersection.ToSlice())
		})
	}
}

func TestLength(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           Set[T]
		expectedLen int
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), 0},
		{"Non-empty set", Set[int](map[int]struct{}{1: {}, 2: {}}), 2},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			l := tc.s.Length()
			assert.Equal(t, tc.expectedLen, l)
		})
	}
}

func TestMap(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           Set[T]
		f           func(T) T
		expectedSet Set[T]
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), func(e int) int { return e + 1 }, New[int]()},
		{"Non-empty set", Set[int](map[int]struct{}{1: {}, 2: {}}), func(e int) int { return e + 1 }, Set[int](map[int]struct{}{2: {}, 3: {}})},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			tc.s = Map(tc.s, tc.f)
			assert.Equal(t, tc.expectedSet, tc.s)
		})
	}
}

func TestMerge(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s1          Set[T]
		s2          Set[T]
		expectedSet Set[T]
	}
	testCases := []testCase[int]{
		{"Both empty sets", New[int](), New[int](), New[int]()},
		{"First set empty", New[int](), Set[int](map[int]struct{}{1: {}}), Set[int](map[int]struct{}{1: {}})},
		{"Second set empty", Set[int](map[int]struct{}{1: {}}), New[int](), Set[int](map[int]struct{}{1: {}})},
		{"Non-empty sets", Set[int](map[int]struct{}{1: {}}), Set[int](map[int]struct{}{2: {}}), Set[int](map[int]struct{}{1: {}, 2: {}})},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			s := tc.s1.Merge(tc.s2)
			assert.Equal(t, tc.expectedSet, s)
		})
	}
}

func TestReduce(t *testing.T) {
	type testCase[T comparable] struct {
		testName      string
		s             Set[T]
		f             func(int, T) int
		initialValue  int
		expectedValue int
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), func(acc int, e int) int { return acc + e }, 0, 0},
		{"Non-empty set", Set[int](map[int]struct{}{1: {}, 2: {}}), func(acc int, e int) int { return acc + e }, 0, 3},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			value := Reduce(tc.s, tc.f, tc.initialValue)
			assert.Equal(t, tc.expectedValue, value)
		})
	}
}

func TestSubtract(t *testing.T) {
	type testCase[T comparable] struct {
		testName    string
		s           Set[T]
		otherSet    Set[T]
		expectedSet Set[T]
	}
	testCases := []testCase[int]{
		{"both empty", New[int](), New[int](), New[int]()},
		{"s empty", New[int](), Set[int]{1: struct{}{}}, New[int]()},
		{"other empty", Set[int]{1: struct{}{}}, New[int](), Set[int]{1: struct{}{}}},
		{"no subtract", Set[int]{1: struct{}{}}, Set[int]{2: struct{}{}}, Set[int]{1: struct{}{}}},
		{"empty result", Set[int]{1: struct{}{}}, Set[int]{1: struct{}{}}, New[int]()},
		{"non empty result", Set[int]{1: struct{}{}, 2: struct{}{}}, Set[int]{1: struct{}{}}, Set[int]{2: struct{}{}}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			actual := tc.s.Subtract(tc.otherSet)
			assert.ElementsMatch(t, tc.expectedSet.ToSlice(), actual.ToSlice())
		})
	}
}

func TestToSlice(t *testing.T) {
	type testCase[T comparable] struct {
		testName   string
		s          Set[T]
		expectedSl []T
	}
	testCases := []testCase[int]{
		{"Empty set", New[int](), []int{}},
		{"Non-empty set", Set[int](map[int]struct{}{1: {}, 2: {}}), []int{1, 2}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			sl := tc.s.ToSlice()
			assert.ElementsMatch(t, tc.expectedSl, sl)
		})
	}
}
