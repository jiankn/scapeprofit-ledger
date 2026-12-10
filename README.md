# ScapeProfit Ledger

Combine Old School RuneScape flip ledger backups and turn completed trades into
per-item JSON reports. Merge copies by trade ID before tracking volume or
comparing recorded buy and sell totals. Runs locally with the Go standard library.

Open the flip ledger in [ScapeProfit GE Tracker](https://scapeprofit.com/ge-tracker/)
and choose **Export CSV**. Save each export as a separate file to keep a record
of your completed trades.

## Install and run

With Go 1.24 or later:

```sh
go install github.com/jiankn/scapeprofit-ledger/cmd/scapeprofit-ledger@v0.2.0
scapeprofit-ledger january.csv february.csv > report.json
```

Add the Go binary directory to your PATH if necessary. Run
`scapeprofit-ledger --help` for usage, or pipe a single CSV into the command.
[Example input and format guide](https://jiankn.github.io/scapeprofit-ledger/).

The output is grouped by numeric item ID and written in that order. Amounts
are measured in GP. Gross gain is sale proceeds minus recorded
purchase costs, before Grand Exchange fees. All GP and unit totals are decimal
strings so downstream JavaScript can parse them with `BigInt` when needed.
Repeated IDs are counted once. Conflicting records with the same ID cause an error.

Use `--since` and `--until` before the filenames to filter by recorded date.
Dates use UTC midnight, with `--since` included and `--until` excluded.
See the [date filters guide](https://scapeprofit-ledger.readthedocs.io/en/latest/utc-date-filters/).

## Go API

```go
f, err := os.Open("ledger.csv")
if err != nil {
    return err
}
defer f.Close()
items, err := ledger.Summarize(f)
```

Import `github.com/jiankn/scapeprofit-ledger` as `ledger`. See the
[Go API reference](https://pkg.go.dev/github.com/jiankn/scapeprofit-ledger)
and report issues in the [source repository](https://github.com/jiankn/scapeprofit-ledger/issues).

MIT licensed. Independent project for Old School RuneScape players.
