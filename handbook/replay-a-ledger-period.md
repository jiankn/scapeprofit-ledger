# Save a ledger report you can regenerate

Export your completed trades from <https://scapeprofit.com/> using the flip
ledger. Save the export as `ledger.csv` and record its SHA-256 digest with
`sha256sum ledger.csv` on Linux or `Get-FileHash ledger.csv` in PowerShell.
The digest identifies the input bytes. Keep the CLI version and date range so
you can also identify the command that produced the report.

```sh
go install github.com/jiankn/scapeprofit-ledger/cmd/scapeprofit-ledger@v0.2.0
scapeprofit-ledger --since 2026-12-01 --until 2027-01-01 ledger.csv > december.json
```

The date range includes the first day of December and excludes the first day
of January in UTC. If you process multiple local exports, save the filename
and digest for each, and list them all in the same run. Duplicate trades are
removed by ID. A conflicting trade ID or invalid record fails the command
before it emits a JSON report.

Save the new report under a separate filename when replaying the period.
Confirm the command succeeded before comparing the two outputs. If the input
digests match, check the CLI version and date flags before investigating the
totals. Reports contain recorded gross gain by item ID.
