# Compare two retained ledger snapshots by item ID

Export two backups from the [ScapeProfit GE Tracker](https://scapeprofit.com/ge-tracker/).
To compare an earlier period with a later one, run the CLI once on each
CSV. A merged report answers a different question: it summarizes the
union of the distinct trades.

```sh
scapeprofit-ledger earlier.csv > earlier.json
scapeprofit-ledger later.csv > later.json
```

Compare only snapshots whose earlier history is also present in the later
snapshot. A smaller later count, or an item ID disappearing entirely, can
indicate a reset or a trimmed export. File count cannot prove that all of the
earlier trade IDs are still present. If you need that guarantee, compare the
CSV trade ID sets before subtracting the reports.

```python
import json
from pathlib import Path

def by_item(path):
    rows = json.loads(Path(path).read_text(encoding="utf-8-sig"))
    return {row["itemId"]: row for row in rows}

earlier, later = by_item("earlier.json"), by_item("later.json")
for item_id, old in earlier.items():
    if item_id not in later or later[item_id]["trades"] < old["trades"]:
        raise ValueError(f"Possible missing history for item {item_id}")

for item_id, current in later.items():
    old = earlier.get(item_id, {})
    delta = int(current["grossGainGp"]) - int(old.get("grossGainGp", "0"))
    print(item_id, delta)
```

The result is the change in gross GP by numeric item ID. Names can change
between captures. An item can also have negative gain over the period
without any loss of trade history.
