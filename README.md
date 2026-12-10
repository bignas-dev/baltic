# Fuel Delivery Pricing

## Parts done

Task 1, Task 2 and Bonus 1.

## Quick Start

```console
git clone https://github.com/bignas-dev/baltic
cd baltic/
go build -o exec .
printf "25\n0.52\n2024-01-01\n2024-01-31\n" | ./exec
```

## Decimal library

The program uses [`github.com/shopspring/decimal`](https://github.com/shopspring/decimal) for numbers and std `date` library for parsing dates.


## AI usage

I used an AI coding assistant (OpenCode) to write the prototype. Then I human-reviewed and patched up the code myself.
