package day05

import (
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/containers/set"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 5

// init registers the solver for day 05
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 05
type Solver struct {
	buttons []button
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

func (s Solver) allValues() set.Set[int] {
	values := set.New[int]()
	startValues := set.New[int]()
	startValues.Add(0)
	for len(startValues) > 0 {
		newValues := set.New[int]()
		for sv := range startValues {
			newValues = newValues.Merge(s.valuesForAllButtons(sv))
		}
		oldLength := len(values)
		startValues = newValues.Subtract(values)
		values = values.Merge(newValues)
		newLength := len(values)
		if oldLength == newLength {
			break
		}
	}
	return values
}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	buttondefs := strings.Split(lines[0], " ")
	s.buttons = make([]button, len(buttondefs))
	for i, buttondef := range buttondefs {
		s.buttons[i] = fromButtondef(buttondef)
	}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	values := s.valuesAfterN(3)
	sum := slices.Sum(values.ToSlice())
	return stringutils.Itoa(sum)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	s.parse(lines)
	values := s.allValues()
	sum := slices.Sum(values.ToSlice())
	return stringutils.Itoa(sum)
}

func (s Solver) valuesAfterN(n int) set.Set[int] {
	values := set.New[int]()
	startValues := set.New[int]()
	startValues.Add(0)
	for range n {
		newValues := set.New[int]()
		for sv := range startValues {
			newValues = newValues.Merge(s.valuesForAllButtons(sv))
		}
		startValues = newValues.Subtract(values)
		values = values.Merge(newValues)
	}
	return values
}

func (s Solver) valuesForAllButtons(sv int) set.Set[int] {
	values := set.New[int]()
	for _, b := range s.buttons {
		value := b(sv)
		if value > 9999 {
			continue
		}
		values.Add(value)
	}
	return values
}

type button func(input int) int

func fromButtondef(s string) button {
	s = s[1 : len(s)-1]
	arrow := "->"
	switch {
	case stringutils.IsInteger(s):
		a := stringutils.Atoi(s)
		return func(input int) int {
			return 10*input + a
		}
	case s[0] == '*':
		a := stringutils.Atoi(s[1:])
		return func(input int) int {
			return input * a
		}
	case s[0] == '/':
		a := stringutils.Atoi(s[1:])
		return func(input int) int {
			return input / a
		}
	case strings.Contains(s, arrow):
		parts := strings.Split(s, arrow)
		a := parts[0]
		b := parts[1]
		return func(input int) int {
			inputString := stringutils.Itoa(input)
			inputString = strings.ReplaceAll(inputString, a, b)
			return stringutils.Atoi(inputString)
		}
	case s == "oct":
		return func(input int) int {
			if input == 0 {
				return 0
			}
			result := ""
			for ; input > 0; input /= 8 {
				result = stringutils.Itoa(input%8) + result
			}
			return stringutils.Atoi(result)
		}
	case s == "bksp":
		return func(input int) int {
			return input / 10
		}
	}
	panic("unknown button")
}
