# Run ScapeProfit Ledger in a container

Export the completed trades you want to summarize from [ScapeProfit GE Tracker](https://scapeprofit.com/ge-tracker/).
The container reads a CSV stream on standard input and emits JSON on standard
output. You can run it without network access or a writable container
filesystem. The example uses the tracked synthetic ledger.

```sh
docker build -t scapeprofit-ledger:local .
docker run --rm -i --network none --read-only scapeprofit-ledger:local \
  --since 2026-12-09 --until 2026-12-10 < examples/ledger.csv > report.json
```

The report includes two item records with gross gains of 60 and 70 GP.
The date window starts at midnight UTC and excludes its end date. Keep the
source CSV and report outside the image. When running a release in a scheduled
job, pin the image by digest once the registry image is available.
