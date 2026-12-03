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
	defer func() {
		err := recover()
		typedErr, ok := err.(error)
		if ok {
			fmt.Println(typedErr.Error())
		} else {
			fmt.Println(err)
		}
		os.Exit(1)
	}()
	fmt.Println("Benchmarking")
	root := os.Getenv("AOC_HOME")
	existingFile := filepath.Join(root, "benchmark.json")
	existing := result.FromFile(existingFile)
	fmt.Println("Parsed existing results")
	benchmarkResult := result.ParseBenchmarkResult("/tmp/aoc/benchmark-results.txt")
	existing.Merge(benchmarkResult)
	fmt.Println("Updated results with new benchmark values")
	existing.SaveToFile(existingFile)
	fmt.Println("Saved updated results to benchmark.json")
	values := newTemplateValues(existing)
	templatePath := filepath.Join(root, "cmd/benchmark/templates/benchmark.md.tmpl")
	destinationPath := filepath.Join(root, "benchmark.md")
	instantiateFile(templatePath, destinationPath, values)
	fmt.Println("Done")
}
