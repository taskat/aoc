package year2026

import (
	"github.com/taskat/aoc/cmd/main/years"
	"github.com/taskat/aoc/internal/years/2026/days"
	_ "github.com/taskat/aoc/internal/years/2026/imports"
)

// init register the year's collection of solvers
func init() {
	years.AddYear(days.Year, days.Current)
}
