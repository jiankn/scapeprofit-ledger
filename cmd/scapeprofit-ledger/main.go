package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jiankn/scapeprofit-ledger"
)

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	flags := flag.NewFlagSet("scapeprofit-ledger", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	sinceText := flags.String("since", "", "First UTC date to include, as YYYY-MM-DD")
	untilText := flags.String("until", "", "First UTC date to exclude, as YYYY-MM-DD")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			_, err = fmt.Fprintln(stdout, "Usage: scapeprofit-ledger [--since YYYY-MM-DD] [--until YYYY-MM-DD] [export.csv ...]\nDates are UTC. Since is inclusive, and until is exclusive. Read stdin when no files are supplied.")
		}
		return err
	}
	since, err := parseDate("since", *sinceText)
	if err != nil {
		return err
	}
	until, err := parseDate("until", *untilText)
	if err != nil {
		return err
	}
	var sources []io.Reader
	for _, path := range flags.Args() {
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
	report, err := ledger.SummarizeBetween(since, until, sources...)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}

func parseDate(flagName, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	date, err := time.Parse(time.DateOnly, value)
	if err != nil || date.IsZero() || date.Year() < 1 {
		return time.Time{}, fmt.Errorf("--%s must be a valid UTC date in YYYY-MM-DD format", flagName)
	}
	return date, nil
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
