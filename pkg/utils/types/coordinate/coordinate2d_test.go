package coordinate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/taskat/aoc/pkg/utils/types"
)

func TestFromIndexes(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		i        T
		j        T
		expected Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Test 1", 1, 2, Coordinate2D[int]{X: 2, Y: -1}},
		{"Test 2", 3, 4, Coordinate2D[int]{X: 4, Y: -3}},
		{"Test negative", -1, -2, Coordinate2D[int]{X: -2, Y: 1}},
		{"Test zero", 0, 0, Coordinate2D[int]{X: 0, Y: 0}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := FromIndexes(tc.i, tc.j)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestNewCoordinate2D(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		x        T
		y        T
		expected Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Test 1", 1, 2, Coordinate2D[int]{X: 1, Y: 2}},
		{"Test 2", 3, 4, Coordinate2D[int]{X: 3, Y: 4}},
		{"Test negative", -1, -2, Coordinate2D[int]{X: -1, Y: -2}},
		{"Test zero", 0, 0, Coordinate2D[int]{X: 0, Y: 0}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := NewCoordinate2D(tc.x, tc.y)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestAdd2D(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		other    Coordinate2D[T]
		expected Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 3, Y: 4}, Coordinate2D[int]{X: 4, Y: 6}},
		{"Test 2", Coordinate2D[int]{X: 3, Y: 4}, Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 4, Y: 6}},
		{"Test negative", Coordinate2D[int]{X: -1, Y: -2}, Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 0, Y: 0}},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, Coordinate2D[int]{X: 0, Y: 0}, Coordinate2D[int]{X: 0, Y: 0}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Add(tc.other)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestColumn(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		expected T
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: -2}, 1},
		{"Test 2", Coordinate2D[int]{X: 3, Y: -4}, 3},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Column()
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test for panic
	testCases = []testCase[int]{
		{"Not 2D slice", Coordinate2D[int]{X: 1, Y: 2}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			assert.Panics(t, func() { tc.c.Column() })
		})
	}
}

func TestEqual2D(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		other    Coordinate2D[T]
		expected bool
	}
	testCases := []testCase[int]{
		{"Equal", Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 1, Y: 2}, true},
		{"Not equal", Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 3, Y: 4}, false},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Equal(tc.other)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestGo(t *testing.T) {
	type testCase[T types.Real] struct {
		testName  string
		c         Coordinate2D[T]
		direction Direction
		expected  Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Up", Coordinate2D[int]{X: 1, Y: 2}, Up(), Coordinate2D[int]{X: 1, Y: 3}},
		{"Up Right", Coordinate2D[int]{X: 1, Y: 2}, UpRight(), Coordinate2D[int]{X: 2, Y: 3}},
		{"Right", Coordinate2D[int]{X: 1, Y: 2}, Right(), Coordinate2D[int]{X: 2, Y: 2}},
		{"Down Right", Coordinate2D[int]{X: 1, Y: 2}, DownRight(), Coordinate2D[int]{X: 2, Y: 1}},
		{"Down", Coordinate2D[int]{X: 1, Y: 2}, Down(), Coordinate2D[int]{X: 1, Y: 1}},
		{"Down Left", Coordinate2D[int]{X: 1, Y: 2}, DownLeft(), Coordinate2D[int]{X: 0, Y: 1}},
		{"Left", Coordinate2D[int]{X: 1, Y: 2}, Left(), Coordinate2D[int]{X: 0, Y: 2}},
		{"Up Left", Coordinate2D[int]{X: 1, Y: 2}, UpLeft(), Coordinate2D[int]{X: 0, Y: 3}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Go(tc.direction)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestGoN(t *testing.T) {
	type testCase[T types.Real] struct {
		testName  string
		c         Coordinate2D[T]
		direction Direction
		n         int
		expected  Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Up", Coordinate2D[int]{X: 1, Y: 2}, Up(), 1, Coordinate2D[int]{X: 1, Y: 3}},
		{"Up Right", Coordinate2D[int]{X: 1, Y: 2}, UpRight(), 1, Coordinate2D[int]{X: 2, Y: 3}},
		{"Right", Coordinate2D[int]{X: 1, Y: 2}, Right(), 1, Coordinate2D[int]{X: 2, Y: 2}},
		{"Down Right", Coordinate2D[int]{X: 1, Y: 2}, DownRight(), 1, Coordinate2D[int]{X: 2, Y: 1}},
		{"Down", Coordinate2D[int]{X: 1, Y: 2}, Down(), 1, Coordinate2D[int]{X: 1, Y: 1}},
		{"Down Left", Coordinate2D[int]{X: 1, Y: 2}, DownLeft(), 1, Coordinate2D[int]{X: 0, Y: 1}},
		{"Left", Coordinate2D[int]{X: 1, Y: 2}, Left(), 1, Coordinate2D[int]{X: 0, Y: 2}},
		{"Up Left", Coordinate2D[int]{X: 1, Y: 2}, UpLeft(), 1, Coordinate2D[int]{X: 0, Y: 3}},
		{"Up 2", Coordinate2D[int]{X: 1, Y: 2}, Up(), 2, Coordinate2D[int]{X: 1, Y: 4}},
		{"Up Right 2", Coordinate2D[int]{X: 1, Y: 2}, UpRight(), 2, Coordinate2D[int]{X: 3, Y: 4}},
		{"Right 2", Coordinate2D[int]{X: 1, Y: 2}, Right(), 2, Coordinate2D[int]{X: 3, Y: 2}},
		{"Down Right 2", Coordinate2D[int]{X: 1, Y: 2}, DownRight(), 2, Coordinate2D[int]{X: 3, Y: 0}},
		{"Down 2", Coordinate2D[int]{X: 1, Y: 2}, Down(), 2, Coordinate2D[int]{X: 1, Y: 0}},
		{"Down Left 2", Coordinate2D[int]{X: 1, Y: 2}, DownLeft(), 2, Coordinate2D[int]{X: -1, Y: 0}},
		{"Left 2", Coordinate2D[int]{X: 1, Y: 2}, Left(), 2, Coordinate2D[int]{X: -1, Y: 2}},
		{"Up Left 2", Coordinate2D[int]{X: 1, Y: 2}, UpLeft(), 2, Coordinate2D[int]{X: -1, Y: 4}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.GoN(tc.direction, tc.n)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestI(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		expected T
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: -2}, 2},
		{"Test 2", Coordinate2D[int]{X: 3, Y: -4}, 4},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.I()
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test for panic
	testCases = []testCase[int]{
		{"Not 2D slice", Coordinate2D[int]{X: 1, Y: 2}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			assert.Panics(t, func() { tc.c.I() })
		})
	}
}

func TestIn2DSlice(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		width    T
		height   T
		expected bool
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: -2}, 10, 10, true},
		{"Test 2", Coordinate2D[int]{X: 3, Y: -4}, 10, 10, true},
		{"Test negative", Coordinate2D[int]{X: -1, Y: -2}, 10, 10, false},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, 10, 10, true},
		{"Test out of bounds", Coordinate2D[int]{X: 10, Y: -10}, 10, 10, false},
		{"Test out of bounds 2", Coordinate2D[int]{X: 10, Y: -9}, 10, 10, false},
		{"Test out of bounds 3", Coordinate2D[int]{X: 9, Y: -10}, 10, 10, false},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.In2DSlice(tc.width, tc.height)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestIs2DSlice(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		expected bool
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: -2}, true},
		{"Test 2", Coordinate2D[int]{X: 3, Y: -4}, true},
		{"Y out of bounds", Coordinate2D[int]{X: 1, Y: 2}, false},
		{"X out of bounds", Coordinate2D[int]{X: -1, Y: -2}, false},
		{"Both out of bounds", Coordinate2D[int]{X: -1, Y: 2}, false},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, true},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Is2DSliceCoord()
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestInLimits2D(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		minX     T
		minY     T
		maxX     T
		maxY     T
		expected bool
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: 2}, 0, 0, 10, 10, true},
		{"Test 2", Coordinate2D[int]{X: 3, Y: 4}, 0, 0, 10, 10, true},
		{"Test negative", Coordinate2D[int]{X: -1, Y: -2}, 0, 0, 10, 10, false},
		{"Test negative 2", Coordinate2D[int]{X: -1, Y: -2}, -10, -10, 10, 10, true},
		{"Test lower edge", Coordinate2D[int]{X: 0, Y: 0}, 0, 0, 10, 10, true},
		{"Test upper edge", Coordinate2D[int]{X: 10, Y: 10}, 0, 0, 10, 10, true},
		{"Test out of bounds", Coordinate2D[int]{X: 10, Y: 10}, 0, 0, 9, 9, false},
		{"Test out of bounds 2", Coordinate2D[int]{X: 10, Y: 9}, 0, 0, 9, 9, false},
		{"Test out of bounds 3", Coordinate2D[int]{X: 9, Y: 10}, 0, 0, 9, 9, false},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.InLimits(tc.minX, tc.minY, tc.maxX, tc.maxY)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestJ(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		expected T
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: -2}, 1},
		{"Test 2", Coordinate2D[int]{X: 3, Y: -4}, 3},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.J()
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test for panic
	testCases = []testCase[int]{
		{"Not 2D slice", Coordinate2D[int]{X: 1, Y: 2}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			assert.Panics(t, func() { tc.c.J() })
		})
	}
}

func TestManhattanDistance2D(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		other    Coordinate2D[T]
		expected T
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 3, Y: 4}, 4},
		{"Test 2", Coordinate2D[int]{X: 3, Y: 4}, Coordinate2D[int]{X: 1, Y: 2}, 4},
		{"Test negative", Coordinate2D[int]{X: -1, Y: -2}, Coordinate2D[int]{X: 1, Y: 2}, 6},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, Coordinate2D[int]{X: 0, Y: 0}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.ManhattanDistance(tc.other)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestMove(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		dir      Direction
		expected Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Test Up", Coordinate2D[int]{X: 1, Y: 2}, Up(), Coordinate2D[int]{X: 1, Y: 3}},
		{"Test Down", Coordinate2D[int]{X: 1, Y: 2}, Down(), Coordinate2D[int]{X: 1, Y: 1}},
		{"Test Left", Coordinate2D[int]{X: 1, Y: 2}, Left(), Coordinate2D[int]{X: 0, Y: 2}},
		{"Test Right", Coordinate2D[int]{X: 1, Y: 2}, Right(), Coordinate2D[int]{X: 2, Y: 2}},
		{"Test UpRight", Coordinate2D[int]{X: 1, Y: 2}, UpRight(), Coordinate2D[int]{X: 2, Y: 3}},
		{"Test UpLeft", Coordinate2D[int]{X: 1, Y: 2}, UpLeft(), Coordinate2D[int]{X: 0, Y: 3}},
		{"Test DownRight", Coordinate2D[int]{X: 1, Y: 2}, DownRight(), Coordinate2D[int]{X: 2, Y: 1}},
		{"Test DownLeft", Coordinate2D[int]{X: 1, Y: 2}, DownLeft(), Coordinate2D[int]{X: 0, Y: 1}},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, Up(), Coordinate2D[int]{X: 0, Y: 1}},
		{"Test negative", Coordinate2D[int]{X: -1, Y: -2}, Up(), Coordinate2D[int]{X: -1, Y: -1}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			tc.c.Move(tc.dir)
			assert.Equal(t, tc.expected, tc.c)
		})
	}
}

func TestNeighbors(t *testing.T) {
	type testCase[T types.Real] struct {
		testName   string
		c          Coordinate2D[T]
		directions []Direction
		expected   map[Direction]Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Nil directions", Coordinate2D[int]{X: 1, Y: 2}, nil, map[Direction]Coordinate2D[int]{}},
		{"Empty directions", Coordinate2D[int]{X: 1, Y: 2}, []Direction{}, map[Direction]Coordinate2D[int]{}},
		{"Up", Coordinate2D[int]{X: 1, Y: 2}, []Direction{Up()}, map[Direction]Coordinate2D[int]{Up(): {X: 1, Y: 3}}},
		{"4 directions", Coordinate2D[int]{X: 1, Y: 2}, []Direction{Up(), Right(), Down(), Left()}, map[Direction]Coordinate2D[int]{Up(): {X: 1, Y: 3}, Right(): {X: 2, Y: 2}, Down(): {X: 1, Y: 1}, Left(): {X: 0, Y: 2}}},
		{"8 directions", Coordinate2D[int]{X: 1, Y: 2}, []Direction{Up(), UpRight(), Right(), DownRight(), Down(), DownLeft(), Left(), UpLeft()}, map[Direction]Coordinate2D[int]{Up(): {X: 1, Y: 3}, UpRight(): {X: 2, Y: 3}, Right(): {X: 2, Y: 2}, DownRight(): {X: 2, Y: 1}, Down(): {X: 1, Y: 1}, DownLeft(): {X: 0, Y: 1}, Left(): {X: 0, Y: 2}, UpLeft(): {X: 0, Y: 3}}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Neighbors(tc.directions)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestRow(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		expected T
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: -2}, 2},
		{"Test 2", Coordinate2D[int]{X: 3, Y: -4}, 4},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Row()
			assert.Equal(t, tc.expected, result)
		})
	}
	// Test for panic
	testCases = []testCase[int]{
		{"Not 2D slice", Coordinate2D[int]{X: 1, Y: 2}, 0},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			assert.Panics(t, func() { tc.c.Row() })
		})
	}
}

func TestCoordinateString2D(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		expected string
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: 2}, "(1, 2)"},
		{"Test 2", Coordinate2D[int]{X: 3, Y: 4}, "(3, 4)"},
		{"Test negative", Coordinate2D[int]{X: -1, Y: -2}, "(-1, -2)"},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, "(0, 0)"},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.String()
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestSub2D(t *testing.T) {
	type testCase[T types.Real] struct {
		testName string
		c        Coordinate2D[T]
		other    Coordinate2D[T]
		expected Coordinate2D[T]
	}
	testCases := []testCase[int]{
		{"Test 1", Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 3, Y: 4}, Coordinate2D[int]{X: -2, Y: -2}},
		{"Test 2", Coordinate2D[int]{X: 3, Y: 4}, Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: 2, Y: 2}},
		{"Test negative", Coordinate2D[int]{X: -1, Y: -2}, Coordinate2D[int]{X: 1, Y: 2}, Coordinate2D[int]{X: -2, Y: -4}},
		{"Test zero", Coordinate2D[int]{X: 0, Y: 0}, Coordinate2D[int]{X: 0, Y: 0}, Coordinate2D[int]{X: 0, Y: 0}},
	}
	for _, tc := range testCases {
		t.Run(tc.testName, func(t *testing.T) {
			result := tc.c.Sub(tc.other)
			assert.Equal(t, tc.expected, result)
		})
	}
}
