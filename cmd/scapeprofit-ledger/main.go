package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/jiankn/scapeprofit-ledger"
)

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(stdout, "Usage: scapeprofit-ledger [export.csv ...]\nRead stdin when no files are supplied. Output is JSON grouped by item.")
		return err
	}
	var sources []io.Reader
	for _, path := range args {
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		sources = append(sources, file)
	}
	if len(sources) == 0 {
		sources = []io.Reader{stdin}
	}
	report, err := ledger.Summarize(sources...)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
