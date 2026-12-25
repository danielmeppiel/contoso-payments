# Harbour Supplies billing

A made-up legacy program. It reads one order as JSON and prints the statement
that customers get by post, then the line that accounting imports:

    go run ./cmd/bill < examples/order-1041.json

It was written in 2011 and keeps money as floating point pounds.
