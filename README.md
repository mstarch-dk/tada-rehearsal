# stockroom

Prints which items in a stock list need to be reordered.

```bash
make build
bin/stockroom -threshold 5 -page-size 20 testdata/stock.csv
```

The stock list is a CSV file with the columns `sku`, `name` and `quantity`. An item is low when its quantity is at or below the threshold.

## What this repository is for

It tries out [tada](https://github.com/mstarch-dk/tada), where agents work on code. It holds nothing of value, its bugs are there on purpose, and nobody uses the program.
