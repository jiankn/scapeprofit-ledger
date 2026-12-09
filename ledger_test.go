package ledger

import (
	"reflect"
	"strings"
	"testing"
)

const header = "id,itemId,itemName,buy,sell,quantity,createdAt\n"
const sample = `trade-1,2,"Cannonball, ""example""",80,100,4,2026-12-09T12:00:00.000Z` + "\n"

func TestSummarizeDeduplicatesQuotedBackups(t *testing.T) {
	first := "\ufeff" + strings.ReplaceAll(header+sample, "\n", "\r\n")
	second := header + sample + "trade-2,2,Cannonball,110,100,2,2026-12-09T13:00:00Z\n"
	got, err := Summarize(strings.NewReader(first), strings.NewReader(second))
	want := []ItemSummary{{ItemID: 2, Name: "Cannonball", Trades: 2, Units: "6",
		BoughtGP: "540", SoldGP: "600", GrossGainGP: "60"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("Summarize returned %+v, %v; want %+v", got, err, want)
	}
}

func TestSummarizeRejectsConflictingIDs(t *testing.T) {
	second := strings.Replace(sample, ",80,", ",81,", 1)
	got, err := Summarize(strings.NewReader(header + sample + second))
	if got != nil || err == nil || !strings.Contains(err.Error(), "conflicting trade ID") {
		t.Fatalf("expected an error and no report, got %+v, %v", got, err)
	}
}

func TestSummarizeKeepsOverflowingTotalsExact(t *testing.T) {
	csv := header + "large,2,Cannonball,9007199254740991,0,9007199254740991,2026-12-09T13:00:00Z\n"
	got, err := Summarize(strings.NewReader(csv))
	if err != nil || len(got) != 1 || got[0].GrossGainGP != "-81129638414606663681390495662081" {
		t.Fatalf("expected an exact loss, got %+v, %v", got, err)
	}
}
