package day11

import (
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 11

// init registers the solver for day 11
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 11
type Solver struct {
	instructions []instruction
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

func (s Solver) executeInstruction(acc int) int {
	for _, instruction := range s.instructions {
		acc = instruction.execute(acc)
	}
	return acc
}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.instructions = slices.Map(lines, parseInstruction)
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	location := s.executeInstruction(2026)
	return stringutils.Itoa(location)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	return ""
}

type instruction struct {
	num       int
	op        operator
	condition *condition
}

func parseInstruction(line string) instruction {
	line, _ = strings.CutPrefix(line, "acc = ")
	parts := strings.Split(line, " if ")
	op := parseOperator(parts[0])
	operands := strings.Split(parts[0], " ")
	var num int
	if op == add {
		num = stringutils.Atoi(operands[2])
	} else {
		num = stringutils.Atoi(operands[0])
	}
	var cond *condition
	if len(parts) > 1 {
		cond = parseCondition(parts[1])
	}
	return instruction{num: num, op: op, condition: cond}
}

func (i instruction) execute(acc int) int {
	if i.condition == nil || i.condition.eval(acc) {
		return i.op.do(acc, i.num)
	}
	return acc
}

type operator int

const (
	add operator = iota
	subtract
)

func parseOperator(s string) operator {
	if strings.Contains(s, "+") {
		return add
	}
	return subtract
}

func (o operator) do(acc, x int) int {
	if o == add {
		return acc + x
	}
	return x - acc
}

type condition struct {
	num int
	rel relation
}

func parseCondition(s string) *condition {
	parts := strings.Split(s, " ")
	num := stringutils.Atoi(parts[2])
	rel := lt
	if parts[1] == ">" {
		rel = gt
	}
	return &condition{num: num, rel: rel}
}

func (c condition) eval(acc int) bool {
	return c.rel.use(acc, c.num)
}

type relation int

const (
	lt relation = iota
	gt
)

func (r relation) use(a, b int) bool {
	if r == lt {
		return a < b
	}
	return a > b
}
