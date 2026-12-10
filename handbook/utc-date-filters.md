# Review completed trades by recorded UTC date

Export your completed trades from [ScapeProfit GE Tracker](https://scapeprofit.com/ge-tracker/)
and use the date flags in ledger CLI v0.2.0. Put the flags before any filenames.
The `createdAt` column supplies the recorded time for filtering.

```sh
scapeprofit-ledger --since 2026-12-09 --until 2026-12-10 examples/ledger.csv
```

The sample CSV contains three trades recorded on December 9 UTC. The result
contains two item summaries, one with two Cannonball trades and one with a
Nature rune trade. Running the same sample from December 10 until December 11
returns an empty JSON array.

| Recorded timestamp | In December 9 UTC? |
|---|---|
| `2026-12-09T00:00:00Z` | Yes |
| `2026-12-09T23:45:00Z` | Yes |
| `2026-12-10T00:00:00Z` | No |
| `2026-12-10T00:30:00+08:00` | Yes, 16:30 UTC on December 9 |

For a week, set `--until` to the first day after the week closes. An invalid
date or empty date range causes a nonzero exit. You can omit either flag
for a range with one open end. For a cutoff at a local time other than UTC
midnight, use the Go API's `SummarizeBetween` with exact instants.
