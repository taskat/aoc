package main

import (
	"strings"
	"taskat/aoc/cmd/benchmark/result"
	"text/template"
	"time"
)

const (
	star            = "⭐"
	dailyStarNumber = 2
)

type StarCountRule struct {
	beforeYear int
	starCount  int
}

var rules = [3]StarCountRule{
	{2015, 0},
	{2025, 50},
	{9999, 24},
}

type dayResult interface {
	GetStars() int
}

// collectedStars returns the total number of stars collected across all years
func collectedStars(results FullResult) int {
	total := 0
	for _, year := range results {
		total += year.GetStars()
	}
	return total
}

// customFuncMap returns a template.FuncMap with custom functions for templates
func customFuncMap() template.FuncMap {
	return template.FuncMap{
		"collectedStars": collectedStars,
		"dailyStars":     dailyStars,
		"partTime":       partTime,
		"totalStars":     totalStars,
		"starString":     starString,
		"yearlyMaxStars": yearlyMaxStars,
		"yearlyStars":    yearlyStars,
	}
}

// dailyStars returns a string of star emojis representing the number of stars collected for a day
func dailyStars(day dayResult) string {
	return strings.Repeat(star, day.GetStars())
}

// partTime returns the time taken for a specific part of a day
func partTime(day result.DayResult, part int) string {
	times, ok := day.GetPart(part)
	if !ok {
		return "-"
	}
	return times.String()
}

// starString returns a string of the star emoji
func starString() string {
	return star
}

// totalStars returns the total number of stars available up to the current day in December of the current year
func totalStars() int {
	thisYear := time.Now().Year()
	count := 0
	previousYear := 0
	for _, rule := range rules {
		if thisYear < rule.beforeYear {
			count += (thisYear - previousYear) * rule.starCount
			return count + yearlyMaxStars(thisYear)
		}
		count += (rule.beforeYear - previousYear) * rule.starCount
		previousYear = rule.beforeYear
	}
	panic("invalid year")
}

// yearlyMaxTheoreticalStars returns the theoretical maximum number of stars
// available in a given year. It does not take the current date into calculation
func yearlyMaxTheoreticalStars(year int) int {
	for _, rule := range rules {
		if year < rule.beforeYear {
			return rule.starCount
		}
	}
	panic("invalid year")
}

// yearlyMaxStars returns the maximum stars for a given year
// taking the current date into calculation
func yearlyMaxStars(year int) int {
	thisYear := time.Now().Year()
	if year < thisYear {
		return yearlyMaxTheoreticalStars(year)
	}
	if year > thisYear {
		return 0
	}
	if time.Now().Month() < time.December {
		return 0
	}
	today := time.Now().Day()
	return min(today*dailyStarNumber, yearlyMaxTheoreticalStars(year))
}

// yearlyStars returns the number of stars collected in a given year
func yearlyStars(year result.YearResult) int {
	return year.GetStars()
}
