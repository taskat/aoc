package day07

import (
	"fmt"
	"maps"
	"strings"

	"github.com/taskat/aoc/internal/years/2026/days"
	"github.com/taskat/aoc/pkg/utils/stringutils"
	"github.com/taskat/aoc/pkg/utils/types/coordinate"
)

// day is the day of the solver
const day = 7

// init registers the solver for day 07
func init() {
	days.AddDay(day, &Solver{})
}

// Solver implements the puzzle solver for day 07
type Solver struct {
	locations map[string]coordinate.Coordinate2D[int]
	relatives []relative
	betweens  []between
	mapper    map[string]string
}

// AddHyperParams adds hyper parameters to the solver
func (s *Solver) AddHyperParams(params ...string) {}

func (s *Solver) addSame(a, b string) {
	if a == b {
		return
	}
	aId, aOk := s.mapper[a]
	bId, bOk := s.mapper[b]
	renames := make(map[string]string)
	if aOk && bOk && aId == bId {
		return
	}
	if aOk && bOk {
		for original, mapped := range s.mapper {
			if mapped == bId {
				renames[original] = aId
			}
		}
	}
	if !aOk && !bOk {
		newName := stringutils.Itoa(len(s.mapper) + 1)
		renames[a] = newName
		renames[b] = newName
	}
	if aOk && !bOk {
		renames[b] = aId
	}
	if !aOk && bOk {
		renames[a] = bId
	}
	for oldName, coord := range s.locations {
		if newName, ok := renames[oldName]; ok {
			s.locations[newName] = coord
		}
	}
	for i, relative := range s.relatives {
		if newName, ok := renames[relative.location]; ok {
			relative.location = newName
		}
		if newName, ok := renames[relative.origin]; ok {
			relative.origin = newName
		}
		s.relatives[i] = relative
	}
	for i, between := range s.betweens {
		if newName, ok := renames[between.location]; ok {
			between.location = newName
		}
		if newName, ok := renames[between.a]; ok {
			between.a = newName
		}
		if newName, ok := renames[between.b]; ok {
			between.b = newName
		}
		s.betweens[i] = between
	}
	maps.Copy(s.mapper, renames)
}

func (s *Solver) calculateLocations() {
	oldLength := -1
	for oldLength != len(s.locations) {
		oldLength = len(s.locations)
		s.useRelatives()
		s.useBetweens()
		s.useMix()
	}
}

func (s *Solver) checkForSames() {
	s.mapper = make(map[string]string)
	oldLength := -1
	for oldLength != len(s.mapper) {
		oldLength = len(s.mapper)
		s.checkRelativesForSame()
		s.checkBetweensForSame()
	}
}

func (s *Solver) checkBetweensForSame() {
	for i, bet := range s.betweens {
		for j := i + 1; j < len(s.betweens); j++ {
			otherBet := s.betweens[j]
			if (bet.a == otherBet.a && bet.b == otherBet.b) ||
				(bet.a == otherBet.b && bet.b == otherBet.a) {
				s.addSame(bet.location, otherBet.location)
			}
		}
	}
}

func (s *Solver) checkRelativesForSame() {
	for i, rel := range s.relatives {
		if rel.offset.X == 0 && rel.offset.Y == 0 {
			s.addSame(rel.location, rel.origin)
		}
		for j := i + 1; j < len(s.relatives); j++ {
			otherRel := s.relatives[j]
			if rel.offset.Equal(otherRel.offset) {
				s.addSame(rel.location, otherRel.location)
				s.addSame(rel.origin, otherRel.origin)
			}
			inverseOffset := coordinate.NewCoordinate2D(-rel.offset.X, -rel.offset.Y)
			if inverseOffset.Equal(otherRel.offset) {
				s.addSame(rel.location, otherRel.origin)
				s.addSame(rel.origin, otherRel.location)
			}
		}
	}
}

func (s *Solver) getCoord(location string) (coordinate.Coordinate2D[int], bool) {
	if newName, ok := s.mapper[location]; ok {
		location = newName
	}
	coord, ok := s.locations[location]
	return coord, ok
}

// parse handle the common parsing logic for both parts
func (s *Solver) parse(lines []string) {
	s.locations = make(map[string]coordinate.Coordinate2D[int], len(lines))
	s.relatives = make([]relative, 0)
	s.betweens = make([]between, 0)
	exacts, relatives, betweens := splitLines(lines)
	for _, exact := range exacts {
		s.parseExact(exact)
	}
	fmt.Println("Locations after exacts: ", len(s.locations))
	for _, relative := range relatives {
		s.parseRelative(relative)
	}
	for _, between := range betweens {
		s.parseBetween(between)
	}
	s.checkForSames()
	fmt.Println("Sames: ", len(s.mapper))
	s.calculateLocations()
	fmt.Println("Locations after calculation: ", len(s.locations))
}

func (s *Solver) parseExact(line string) {
	var location string
	var x, y int
	_, err := fmt.Sscanf(line, "%s is at %d,%d", &location, &x, &y)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	s.locations[location] = coordinate.NewCoordinate2D(x, y)
}

func (s *Solver) parseRelative(line string) {
	var location, origin string
	var x, y int
	_, err := fmt.Sscanf(line, "%s is %d,%d from %s", &location, &x, &y, &origin)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	offset := coordinate.NewCoordinate2D(x, y)
	relative := relative{location: location, origin: origin, offset: offset}
	s.relatives = append(s.relatives, relative)
}

func (s *Solver) parseBetween(line string) {
	var location, a, b string
	_, err := fmt.Sscanf(line, "%s is between %s and %s", &location, &a, &b)
	if err != nil {
		panic("cannot parse line:" + err.Error())
	}
	between := between{location: location, a: a, b: b}
	s.betweens = append(s.betweens, between)
}

// SolvePart1 solves part 1 of the puzzle
func (s *Solver) SolvePart1(lines []string) string {
	s.parse(lines)
	location, ok := s.getCoord("SHOVEL")
	if !ok {
		panic("SHOVEL not found")
	}
	return fmt.Sprintf("%d,%d", location.X, location.Y)
}

// SolvePart2 solves part 2 of the puzzle
func (s *Solver) SolvePart2(lines []string) string {
	s.parse(lines)
	location, ok := s.getCoord("X")
	if !ok {
		panic("X not found")
	}
	return fmt.Sprintf("%d,%d", location.X, location.Y)
}

func (s *Solver) useBetweens() {
	for _, between := range s.betweens {
		locationCoord, locationOk := s.locations[between.location]
		aCoord, aOk := s.locations[between.a]
		bCoord, bOk := s.locations[between.b]
		if locationOk && aOk && bOk {
			continue
		}
		if locationOk && aOk {
			offset := locationCoord.Sub(aCoord)
			bCoord = locationCoord.Add(offset)
			s.locations[between.b] = bCoord
		}
		if locationOk && bOk {
			offset := locationCoord.Sub(bCoord)
			aCoord = locationCoord.Add(offset)
			s.locations[between.a] = aCoord
		}
		if aOk && bOk {
			newX := (aCoord.X + bCoord.X) / 2
			newY := (aCoord.Y + bCoord.Y) / 2
			newCoord := coordinate.NewCoordinate2D(newX, newY)
			s.locations[between.location] = newCoord
		}
	}
}

func (s *Solver) useMix() {
	for _, bet := range s.betweens {
		locCoord, locOk := s.getCoord(bet.location)
		aCoord, aOk := s.getCoord(bet.a)
		bCoord, bOk := s.getCoord(bet.b)
		if locOk && !aOk && !bOk {
			for _, rel := range s.relatives {
				if (rel.location == bet.a && rel.origin == bet.b) ||
					(rel.location == bet.b && rel.origin == bet.a) {
					offsetX := rel.offset.X / 2
					offsetY := rel.offset.Y / 2
					offset := coordinate.NewCoordinate2D(offsetX, offsetY)
					aCoord := locCoord.Add(offset)
					bCoord := locCoord.Sub(offset)
					s.locations[bet.a] = aCoord
					s.locations[bet.b] = bCoord
				}
			}
		}
		if !locOk && (aOk || bOk) {
			knownCoord, other := aCoord, bet.b
			if bOk {
				knownCoord, other = bCoord, bet.a
			}
			for _, rel := range s.relatives {
				if rel.location == bet.location && rel.origin == other {
					locCoord := knownCoord.Sub(rel.offset)
					s.locations[rel.location] = locCoord
					s.locations[rel.origin] = locCoord.Sub(rel.offset)
				}
			}
		}

	}
}

func (s *Solver) useRelatives() {
	for _, relative := range s.relatives {
		if originCoord, ok := s.locations[relative.origin]; ok {
			s.locations[relative.location] = originCoord.Add(relative.offset)
		}
		if locationCoord, ok := s.locations[relative.location]; ok {
			s.locations[relative.origin] = locationCoord.Sub(relative.offset)
		}
	}
}

func splitLines(lines []string) ([]string, []string, []string) {
	exacts := make([]string, 0)
	relatives := make([]string, 0)
	betweens := make([]string, 0)
	for _, line := range lines {
		switch {
		case strings.Contains(line, "is at"):
			exacts = append(exacts, line)
		case strings.Contains(line, " from "):
			relatives = append(relatives, line)
		case strings.Contains(line, " between "):
			betweens = append(betweens, line)
		}
	}
	return exacts, relatives, betweens
}

type relative struct {
	location string
	origin   string
	offset   coordinate.Coordinate2D[int]
}

type between struct {
	location string
	a        string
	b        string
}
