# Record where a ledger export came from

Start from <https://scapeprofit.com/>, open the GE Tracker and find the
flip ledger. A local ledger lives in the browser profile that recorded the
trades. Before moving to a new profile or computer, download the CSV and
retain a second copy somewhere private.

Give each export its own filename, such as `ledger-2026-12-10.csv`.
Record the capture time and a checksum separately from the CSV. Use the
hash of the original file before opening it in a spreadsheet.

```powershell
Get-FileHash -LiteralPath ledger-2026-12-10.csv -Algorithm SHA256
```

On Linux, run `sha256sum ledger-2026-12-10.csv`. On macOS, use
`shasum -a 256 ledger-2026-12-10.csv`. Capture the digest, source origin
and date together. If you send the file to another device, compute the hash
again on that device and compare it with the original.

Sharing the hash lets you compare two copies without disclosing individual
trades. Keep a note of any deliberate edits. After editing a file, write its
new hash alongside the original so a later reconciliation can identify
which copy was used.
