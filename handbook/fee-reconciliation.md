# Reconcile fees from actual sale prices

Pick a target margin in the [live 2% GE tax flip finder](https://scapeprofit.com/ge-tracker/)
and keep the modeled sales quote next to your completed fills. The ledger CLI
reports gross gain by item. Use the sale price and quantity of each CSV row
to reconcile the modeled fee with the realized after-fee gain.

For a taxable item, suppose two units bought for 40 GP each sold at different
prices. Calculate the standard fee on each sale price and round down to a
whole GP before multiplying by quantity.

| Bought per unit | Sold per unit | Units | Fee per unit | Net gain |
|---:|---:|---:|---:|---:|
| 40 GP | 49 GP | 1 | 0 GP | 9 GP |
| 40 GP | 75 GP | 1 | 1 GP | 34 GP |

The grouped gross gain is 44 GP and the fees total 1 GP, leaving 43 GP after
fees. Applying 2% to the combined 124 GP sale proceeds and rounding once would
give a 2 GP deduction. When computing the fee from the CSV, apply item
exemptions and the applicable per-item cap before adding fees across rows.
If actual net gain misses the quote's margin, compare the realized prices and
per-row deductions before changing the next bid.
