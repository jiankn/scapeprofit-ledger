# Read the report and handle input errors

The result is a JSON array ordered by item ID. Each row includes trade count,
number of units, total bought and sold amounts, and gross gain. Amounts and
unit totals are strings containing whole decimal numbers.

To find the largest gross gain across all item IDs, parse the strings as
integers. Python integers retain the full value even when many exports are
combined.

```python
import json
from pathlib import Path

items = json.loads(Path("report.json").read_text(encoding="utf-8-sig"))
best = max(items, key=lambda item: int(item["grossGainGp"]), default=None)
if best:
    print(best["itemId"], best["itemName"], best["grossGainGp"])
```

The result measures recorded sell proceeds minus recorded purchase costs
before Grand Exchange fees. Different fee schedules or partial fills need
additional data. The source export records the timestamp saved by the
ledger. Use an exchange timestamp from your own records if you need to
attribute trades to settlement periods.

## Errors that stop the report

| Error | Investigate |
| --- | --- |
| `unexpected columns` | Use a flip ledger export with the original headers in their original order. |
| `invalid item ID, price or quantity` | Check for locale-formatted numbers, missing values, or modified cells. The export uses whole, unsigned values and positive quantity. |
| `invalid timestamp` | Use the original date field, such as `2026-12-09T12:00:00.000Z`. Spreadsheet software can change the format. |
| `conflicting trade ID` | Locate the named ID in the supplied backups. Identify the authoritative record and correct the file or exclude the superseded export. |

An error with `export 2` means the second file supplied to the CLI. The row
number describes the CSV record, with the header as record 1.
