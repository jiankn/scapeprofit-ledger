# Keep an OSRS account and market session reproducible

Use the [ScapeProfit OSRS tools](https://scapeprofit.com/) to review your current account and select a calculation. Keep a small record of each session so that you can explain what changed when you repeat it with different levels, quotes or equipment.

## Record the assumptions

| If your question is about… | Record these inputs | Keep this output |
|---|---|---|
| Account progress | Account and Hiscores mode, capture time, ranked skills and XP | XP by skill for the same mode |
| A Grand Exchange offer | Item ID, side, price, quantity, quote time and the fee classification | Quantity filled and actual prices |
| A money-making route | Each input and output per batch, time per batch, purchase and sale quotes | GP per batch and observed batches per hour |
| A drop streak | Source of the drop rate, eligible attempts and any rule that changes the rate | The probability of the observed outcome |
| A damage comparison | Target, both setups, buffs, timing assumptions and unsupported effects | Accuracy, mean hit and sustained damage rate |

Keep the account name out of a public fixture if it is unnecessary. A synthetic example can reproduce the same arithmetic using the same levels and prices.

## Change one input at a time

For a market route, first hold prices fixed and change throughput. If a batch earns 180 GP with the quoted prices, 270 batches produce 48,600 GP. A run at 360 batches produces 64,800 GP. Then hold throughput fixed and change the output quote. At 360 batches, a reduction from 1,000 GP to 950 GP per item, with a 2% fee and 800 GP in inputs per batch, lowers estimated hourly profit to 47,160 GP.

For combat, hold the target and buffs fixed while changing the setup. Record attack interval separately from the damage estimate. When a phase forces you to stop attacking, note that loss of time in the session record.

## Compare your estimate with what happened

Use a repeatable calculation for the estimate and a separate record of the observed outcome. A recorded offer can have unfilled units, while an estimate can use the whole intended quantity. Save which one you are looking at along with the GP figure.

The [worked scenario fixtures](https://github.com/jiankn/scapeprofit-examples/tree/v0.1.0/fixtures) show how to store inputs in a shareable JSON file. The repository includes a local command that estimates the example results without fetching new quotes.
