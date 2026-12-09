# Reconcile quoted spread with completed trades

Use the [live 2% GE tax flip finder](https://scapeprofit.com/ge-tracker/)
to review current buy and sell quotes when screening items. Record the
timestamp of the quote you used. Later, use your exported ledger to compare
prices, volume and completed quantity against that snapshot.

| Value | Illustrative quote | Completed trade |
|---|---:|---:|
| Buy per item | 800 GP | 810 GP |
| Sell per item | 1,000 GP | 982 GP |
| Quantity | 10 intended | 4 completed |
| Gross gain per item | 200 GP | 172 GP |
| Net gain per item at a 2% fee | 180 GP | 153 GP |
| Net total for the quantity shown | 1,800 GP | 612 GP |

The first column models an offer that would have to fill on both sides.
In the second column, the per-item fee at 982 GP is 19 GP after rounding
down. The completed trade logged 688 GP of gross gain. Its net gain is
612 GP after 76 GP of fees. This example assumes the item is taxable.

For a real reconciliation:

1. Compare quote timestamps against the times you placed your offers.
2. Log the prices and completed quantity. Save the unfilled quantity in
   your own notes if you want to measure how often offers fill.
3. [Build a report across ledger backups](index.md), using item IDs to
   match records across systems.
4. Estimate the fee on each completed sale before aggregation when you
   need net results. Different sale prices can round to different fees.

The CLI's `grossGainGp` field remains gross by design because a backup
stores prices and quantities. See the [report field reference](reports.md)
for interpretation and conflicting-record checks.
