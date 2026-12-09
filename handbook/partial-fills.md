# Keep completed flips separate from pending inventory

Use the [live 2% GE tax flip finder](https://scapeprofit.com/ge-tracker/) to
screen candidates. In your own notes, track planned quantity, purchased
quantity and sold quantity separately. Export the realized part to the
ledger when you can match both sides of a trade.

Suppose 10 units cost 810 GP each. You sell four units for 982 GP and three
for 995 GP. Three units are unsold. Input the completed sales as two separate
trades with a buy price of 810 GP.

| Sold units | Sale GP per item | Tax GP per item | Net contribution |
|---:|---:|---:|---:|
| 4 | 982 | 19 | 612 GP |
| 3 | 995 | 19 | 498 GP |

The seven completed units have 1,243 GP of gross gain and 1,110 GP of net
gain under the standard taxable fee. The three unsold units still tie up
2,430 GP in inventory. When planning the next purchase, subtract that amount
from the cash you would otherwise have available.

The CSV report groups by item and shows gross gain for the completed trades.
To derive net gain, compute each row's fee from its recorded sale price,
apply the appropriate item exemption and multiply by recorded quantity
before aggregation. The ledger export has no open-order snapshot, so keep
unsold quantities in your own inventory record.
