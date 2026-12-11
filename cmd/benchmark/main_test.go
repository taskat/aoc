package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/stretchr/testify/assert"
)

const (
	aocHome           = "/tmp/aoc"
	benchmarkTemplate = "benchmark.md.tmpl"
	dataRoot          = "tests/data"
	previousResults   = "previous.json"
	resultName        = "newresults.txt"
	resultPrefix      = aocHome + "/cmd/benchmark/results"
	templatesFolder   = "templates"
)

func TestMainIntegration(t *testing.T) {
	copyFile(t, filepath.Join(dataRoot, resultName), filepath.Join(resultPrefix, resultName))
	copyFile(t, filepath.Join(dataRoot, previousResults), filepath.Join(resultPrefix, previousResults))
	copyFile(t, filepath.Join(templatesFolder, benchmarkTemplate), filepath.Join(resultPrefix, "..", templatesFolder, benchmarkTemplate))
	t.Setenv("AOC_HOME", aocHome)
	patches := gomonkey.ApplyFunc(time.Now, func() time.Time { return time.Date(2026, time.December, 11, 18, 12, 13, 0, time.UTC) })
	defer func() { patches.Reset() }()

	main()

	data, err := os.ReadFile(filepath.Join(resultPrefix, previousResults))
	assert.Nil(t, err)
	assert.True(t, json.Valid(data))
	markdown, err := os.ReadFile(filepath.Join(resultPrefix, "benchmark.md"))
	assert.Nil(t, err)
	expected, err := os.ReadFile(filepath.Join(dataRoot, "expected-benchmark.md"))
	assert.Nil(t, err)
	assert.Equal(t, expected, markdown)
}

func copyFile(t *testing.T, src, dest string) {
	t.Helper()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, data, 0o644); err != nil {
		t.Fatal(err)
	}
}
