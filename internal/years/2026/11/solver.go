package day11

import (
	"fmt"
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/maps"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
	"github.com/taskat/aoc/pkg/utils/types/infint"
	rangetype "github.com/taskat/aoc/pkg/utils/types/range"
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
	s.parse(lines)
	ranges := make(map[rangetype.Range]int, 1)
	ranges[rangetype.NewInfinity()] = 1
	for i, instruction := range s.instructions {
		newRanges := make(map[rangetype.Range]int, len(ranges))
		for r, occ := range ranges {
			for _, newRange := range instruction.executeOnRange(r) {
				newRanges[newRange] += occ
			}
		}
		if len(ranges) >= 10_000_000 {
			fmt.Println(i)
			break
		}
		ranges = newRanges
	}
	ranges = maps.Filter(ranges, func(r rangetype.Range, i int) bool { return r.Contains(2026) })
	result := maps.Sum(ranges)
	return stringutils.Itoa(result)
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
	num := op.parseOperands(operands)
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

func (i instruction) executeOnRange(r rangetype.Range) []rangetype.Range {
	if i.condition == nil {
		return []rangetype.Range{i.op.transformRange(r, i.num)}
	}
	limit := i.condition.limit()
	if !r.Contains(limit) || (r.End().IsFinite() && limit == r.End().ToInt()) {
		sv := r.SampleValue()
		if i.condition.eval(sv) {
			return []rangetype.Range{i.op.transformRange(r, i.num)}
		}
		return []rangetype.Range{r}
	}
	r1 := rangetype.NewFromInfInts(r.Start(), infint.NewInt(limit))
	r2 := rangetype.NewFromInfInts(infint.NewInt(limit+1), r.End())
	if i.condition.affectsRange(r1) {
		r1 = i.op.transformRange(r1, i.num)
	} else {
		r2 = i.op.transformRange(r2, i.num)
	}
	return []rangetype.Range{r1, r2}
}

type operator interface {
	do(acc, x int) int
	parseOperands(parts []string) int
	transformRange(r rangetype.Range, num int) rangetype.Range
}

func parseOperator(s string) operator {
	if strings.Contains(s, "+") {
		return add{}
	}
	return sub{}
}

type add struct{}

func (add) do(acc, x int) int {
	return acc + x
}

func (add) parseOperands(parts []string) int {
	return stringutils.Atoi(parts[2])
}

func (add) transformRange(r rangetype.Range, num int) rangetype.Range {
	return r.Shift(num)
}

type sub struct{}

func (sub) do(acc, x int) int {
	return x - acc
}

func (sub) parseOperands(parts []string) int {
	return stringutils.Atoi(parts[0])
}

func (sub) transformRange(r rangetype.Range, num int) rangetype.Range {
	return r.Negate().Shift(num)
}

type condition struct {
	num int
	rel relation
}

func parseCondition(s string) *condition {
	parts := strings.Split(s, " ")
	num := stringutils.Atoi(parts[2])
	rel := parseRelation(parts[1])
	return &condition{num: num, rel: rel}
}

func (c condition) affectsRange(r rangetype.Range) bool {
	return c.eval(r.SampleValue())
}

func (c condition) eval(acc int) bool {
	return c.rel.use(acc, c.num)
}

func (c condition) limit() int {
	return c.num + c.rel.offset()
}

type relation interface {
	offset() int
	use(a, b int) bool
}

func parseRelation(s string) relation {
	if s == ">" {
		return gt{}
	}
	return lt{}
}

type lt struct{}

func (lt) offset() int {
	return -1
}

func (lt) use(a, b int) bool {
	return a < b
}

type gt struct{}

func (gt) offset() int {
	return 0
}

func (gt) use(a, b int) bool {
	return a > b
}
