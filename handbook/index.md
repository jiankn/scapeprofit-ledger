# Process overlapping trade backups

Keep an archive of exported trade files and rebuild your report from the whole
archive. This works when each backup contains some of the trades from the
previous backup. The CLI counts identical trade IDs once and fails if two copies
disagree about the same trade.

## Prepare a local archive

Open the flip ledger in [ScapeProfit GE Tracker](https://scapeprofit.com/ge-tracker/),
select **Export CSV**, and save the download in a folder called
`backups`. Use date-stamped filenames so you can trace which export contains
a bad row. The input files can contain game activity, so keep them outside
public repositories.

Install the verified version with Go 1.24 or later.

```sh
go install github.com/jiankn/scapeprofit-ledger/cmd/scapeprofit-ledger@v0.1.0
```

## Replace the report after a successful run

These examples write a temporary report beside the final report. A failed CSV
parse leaves the previous output available.

### Bash

Run from the archive's parent directory with at least one CSV in the archive.

```bash
tmp_report=$(mktemp ./report.json.XXXXXX) || exit 1
trap 'rm -f "$tmp_report"' EXIT
if scapeprofit-ledger backups/*.csv > "$tmp_report"; then
    mv "$tmp_report" report.json
else
    exit 1
fi
```

### PowerShell 7

```powershell
$exports = @(Get-ChildItem -LiteralPath backups -File -Filter '*.csv' |
    Sort-Object Name | Select-Object -ExpandProperty FullName)
if ($exports.Count -eq 0) { throw 'No CSV backups found' }

$tempReport = Join-Path (Get-Location) ("report-" + [guid]::NewGuid() + ".tmp")
try {
    scapeprofit-ledger @exports > $tempReport
    if ($LASTEXITCODE -ne 0) { throw 'Ledger report failed' }
    Move-Item -LiteralPath $tempReport -Destination report.json -Force
} finally {
    if (Test-Path -LiteralPath $tempReport) {
        Remove-Item -LiteralPath $tempReport
    }
}
```

The report reflects the trades in the selected files. Deleting an old backup
can reduce the totals if that backup is the last copy of a trade.
[See report fields and how to diagnose input errors.](reports.md)
