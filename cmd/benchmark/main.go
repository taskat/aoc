package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"taskat/aoc/cmd/benchmark/result"
	"text/template"
	"time"

	"github.com/taskat/aoc/pkg/common"
)

// templateValues represents the values used in the templates
type templateValues struct {
	Date    string
	Results result.FullResult
}

// newTemplateValues creates a new template values
func newTemplateValues(results result.FullResult) templateValues {
	return templateValues{
		Date:    time.Now().Format("2006-01-02 15:04:05"),
		Results: results,
	}
}

// instantiateFile creates a file from a template file
func instantiateFile(src, dest string, values templateValues) {
	fmt.Println("Creating file", dest, "from", src)
	f, err := os.Create(dest)
	common.QuitIfError(err, "Error creating file:")
	defer func() {
		err := f.Close()
		if err != nil {
			panic(err)
		}
	}()
	if strings.HasSuffix(f.Name(), ".txt") {
		return
	}
	err = os.Rename(f.Name(), strings.Replace(f.Name(), ".tmpl", "", 1))
	common.QuitIfError(err, "Error renaming file:")
	templateText, err := os.ReadFile(src)
	common.QuitIfError(err, "Error reading template file:")
	t := template.Must(template.New("file").Funcs(customFuncMap()).Parse(string(templateText)))
	err = t.Execute(f, values)
	common.QuitIfError(err, "Error executing template:")
}

func main() {
	fmt.Println("Benchmarking")
	root := filepath.Join(os.Getenv("AOC_HOME"), "cmd", "benchmark", "results")
	existingPath := filepath.Join(root, "previous.json")
	existing := result.FromFile(existingPath)
	fmt.Println("Parsed existing results")
	fmt.Println(existing)
	newResultPath := filepath.Join(root, "newresults.txt")
	benchmarkResult := result.ParseBenchmarkResult(newResultPath)
	existing.Merge(benchmarkResult)
	fmt.Println("Updated results with new benchmark values")
	existing.SaveToFile(existingPath)
	fmt.Println("Saved updated results to benchmark.json")
	values := newTemplateValues(existing)
	templatePath := filepath.Join(root, "..", "templates", "benchmark.md.tmpl")
	destinationPath := filepath.Join(root, "benchmark.md")
	instantiateFile(templatePath, destinationPath, values)
	fmt.Println("Done")
}
