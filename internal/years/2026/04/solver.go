package day04

import (
	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/slices"
	"github.com/taskat/aoc/pkg/utils/stringutils"
)

// day is the day of the solver
const day = 4

const unknown = '?'

// init registers the solver for day 04
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 04
type Solver struct {
	barcodes []barcode
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.barcodes = make([]barcode, len(lines))
	for i, line := range lines {
		s.barcodes[i] = barcode(line)
	}
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	minInstructions := slices.Map(s.barcodes, barcode.minInstruction)
	sum := slices.Sum(minInstructions)
	return stringutils.Itoa(sum)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	barcode := barcode(slices.Sum(lines))
	min := barcode.minInstruction()
	return stringutils.Itoa(min)
}

type barcode string

func (b barcode) matchInstruction(instr instruction) (instruction, bool) {
	newInstr := instr
	for i, r := range instr {
		if i >= len(b) {
			break
		}
		if r == rune(b[i]) || b[i] == unknown {
			continue
		}
		if r != unknown {
			return newInstr, false
		}
		newInstr = newInstr[:i] + instruction(b[i]) + newInstr[i+1:]
	}
	return newInstr, true
}

func (b barcode) minInstruction() int {
	for i := 1; i < len(b); i++ {
		instr := instruction(b[:i])
		subBarcode := b[i:]
		var printable bool
		_, printable = subBarcode.printable(instruction(instr))
		if printable {
			return i
		}
	}
	return len(b)
}

func (b barcode) printable(instruction instruction) (instruction, bool) {
	instrLen := len(instruction)
	for subBarcode := b; ; subBarcode = subBarcode[min(len(instruction), len(subBarcode)):] {
		var match bool
		instruction, match = subBarcode.matchInstruction(instruction)
		if !match {
			return instruction, false
		}
		if len(subBarcode) <= instrLen {
			break
		}
	}
	return instruction, true
}

type instruction string
