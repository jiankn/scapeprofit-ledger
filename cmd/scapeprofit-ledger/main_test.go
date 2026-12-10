package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jiankn/scapeprofit-ledger"
)

func TestDateFilterAcrossUTCOffsets(t *testing.T) {
	csv := "id,itemId,itemName,buy,sell,quantity,createdAt\n" +
		"before,2,Cannonball,80,100,1,2026-12-09T23:59:59Z\n" +
		"start,2,Cannonball,80,100,2,2026-12-10T08:00:00+08:00\n" +
		"end,2,Cannonball,80,100,1,2026-12-11T00:00:00Z\n"
	var out bytes.Buffer
	if err := run([]string{"--since", "2026-12-10", "--until", "2026-12-11"}, strings.NewReader(csv), &out); err != nil {
		t.Fatal(err)
	}
	var report []ledger.ItemSummary
	if err := json.Unmarshal(out.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	if len(report) != 1 || report[0].GrossGainGP != "40" || report[0].Trades != 1 {
		t.Fatalf("unexpected UTC date report: %v", report)
	}
}

func TestDateFilterRejectsInvalidBounds(t *testing.T) {
	for _, args := range [][]string{
		{"--since", "2026-02-29"},
		{"--since", "2026-12-11", "--until", "2026-12-10"},
	} {
		var out bytes.Buffer
		if err := run(args, strings.NewReader(""), &out); err == nil || out.Len() != 0 {
			t.Fatalf("expected no JSON and an error for %v", args)
		}
	}
}
