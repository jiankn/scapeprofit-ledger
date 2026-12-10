// Package ledger summarizes completed trades from ScapeProfit ledger CSV backups.
//
// Open the flip ledger in the [ScapeProfit GE Tracker] to export a CSV.
// The package combines backups by trade ID and reports gross results by item.
//
// [ScapeProfit GE Tracker]: https://scapeprofit.com/ge-tracker/
package ledger

import (
	"bufio"
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"math/big"
	"slices"
	"strconv"
	"strings"
	"time"
)

var columns = []string{"id", "itemId", "itemName", "buy", "sell", "quantity", "createdAt"}

type trade struct {
	itemID, buy, sell, quantity int64
	name                        string
	recorded                    time.Time
}

// ItemSummary reports one traded item. Unit and GP values are decimal strings
// so JSON consumers can retain exact totals even above the safe integer range.
type ItemSummary struct {
	ItemID      int64  `json:"itemId"`
	Name        string `json:"itemName"`
	Trades      int    `json:"trades"`
	Units       string `json:"units"`
	BoughtGP    string `json:"boughtGp"`
	SoldGP      string `json:"soldGp"`
	GrossGainGP string `json:"grossGainGp"`
}

type itemTotals struct {
	name                string
	lastTrade           time.Time
	trades              int
	units, bought, sold big.Int
}

// Summarize merges one or more ledger exports and returns item totals ordered
// by item ID. Duplicate trades are counted once. Conflicting IDs return an
// error. Gross gain is calculated before Grand Exchange fees.
func Summarize(sources ...io.Reader) ([]ItemSummary, error) {
	return SummarizeBetween(time.Time{}, time.Time{}, sources...)
}

// SummarizeBetween filters by the recorded time. Since is inclusive and until
// is exclusive. A zero time leaves its boundary open. All supplied rows are
// still validated and duplicate IDs still have to agree.
func SummarizeBetween(since, until time.Time, sources ...io.Reader) ([]ItemSummary, error) {
	if !since.IsZero() && !until.IsZero() && !since.Before(until) {
		return nil, fmt.Errorf("since must be before until")
	}
	seen := make(map[string]trade)
	items := make(map[int64]*itemTotals)
	for index, source := range sources {
		if err := collect(source, since, until, seen, items); err != nil {
			return nil, fmt.Errorf("export %d: %w", index+1, err)
		}
	}

	report := make([]ItemSummary, 0, len(items))
	for id, item := range items {
		gain := new(big.Int).Sub(&item.sold, &item.bought)
		report = append(report, ItemSummary{
			ItemID: id, Name: item.name, Trades: item.trades,
			Units: item.units.String(), BoughtGP: item.bought.String(),
			SoldGP: item.sold.String(), GrossGainGP: gain.String(),
		})
	}
	slices.SortFunc(report, func(a, b ItemSummary) int {
		return cmp.Compare(a.ItemID, b.ItemID)
	})
	return report, nil
}

func collect(source io.Reader, since, until time.Time, seen map[string]trade, items map[int64]*itemTotals) error {
	buffer := bufio.NewReader(source)
	if prefix, _ := buffer.Peek(3); string(prefix) == "\ufeff" {
		_, _ = buffer.Discard(3)
	}
	reader := csv.NewReader(buffer)
	reader.FieldsPerRecord = len(columns)
	header, err := reader.Read()
	if err != nil {
		return fmt.Errorf("read CSV header: %w", err)
	}
	if !slices.Equal(header, columns) {
		return fmt.Errorf("unexpected columns, expected %s", strings.Join(columns, ","))
	}

	for record := 2; ; record++ {
		row, err := reader.Read()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("read record %d: %w", record, err)
		}
		entry, err := parse(row)
		if err != nil {
			return fmt.Errorf("record %d: %w", record, err)
		}
		id := row[0]
		if previous, exists := seen[id]; exists {
			if previous != entry {
				return fmt.Errorf("record %d: conflicting trade ID %q", record, id)
			}
			continue
		}
		seen[id] = entry
		if (!since.IsZero() && entry.recorded.Before(since)) ||
			(!until.IsZero() && !entry.recorded.Before(until)) {
			continue
		}

		item := items[entry.itemID]
		if item == nil {
			item = &itemTotals{}
			items[entry.itemID] = item
		}
		if item.trades == 0 || entry.recorded.After(item.lastTrade) ||
			(entry.recorded.Equal(item.lastTrade) && entry.name < item.name) {
			item.name, item.lastTrade = entry.name, entry.recorded
		}
		units := big.NewInt(entry.quantity)
		item.trades++
		item.units.Add(&item.units, units)
		item.bought.Add(&item.bought, new(big.Int).Mul(big.NewInt(entry.buy), units))
		item.sold.Add(&item.sold, new(big.Int).Mul(big.NewInt(entry.sell), units))
	}
}

func parse(row []string) (trade, error) {
	itemID, itemErr := strconv.ParseUint(row[1], 10, 63)
	buy, buyErr := strconv.ParseUint(row[3], 10, 63)
	sell, sellErr := strconv.ParseUint(row[4], 10, 63)
	quantity, quantityErr := strconv.ParseUint(row[5], 10, 63)
	if itemErr != nil || buyErr != nil || sellErr != nil || quantityErr != nil ||
		itemID == 0 || itemID > 9_007_199_254_740_991 || quantity == 0 {
		return trade{}, fmt.Errorf("invalid item ID, price or quantity")
	}
	recorded, err := time.Parse(time.RFC3339Nano, row[6])
	if err != nil {
		return trade{}, fmt.Errorf("invalid timestamp: %w", err)
	}
	if strings.TrimSpace(row[0]) == "" || strings.TrimSpace(row[2]) == "" {
		return trade{}, fmt.Errorf("trade ID and item name are required")
	}
	return trade{
		itemID: int64(itemID), name: row[2], buy: int64(buy), sell: int64(sell),
		quantity: int64(quantity), recorded: recorded.UTC(),
	}, nil
}
