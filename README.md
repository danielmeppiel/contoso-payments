# Harbour Supplies billing

A made-up legacy program. It reads one order as JSON and prints the statement
that customers get by post, then the line that accounting imports:

    go run ./cmd/bill < examples/order-1041.json

It was written in 2011 and kept money as floating point pounds. Amounts are now
whole pence (`money.Amount`). Each line's net amount is worked out exactly and
rounded to a whole penny; its tax is worked out from that rounded net amount and
rounded too; totals add up the rounded lines. Exactly half a penny goes to the
even penny, as finance decided: 1.005 becomes 1.00, 1.015 becomes 1.02.

Orders that only floating point could make sense of still print as they did: NaN,
infinities, amounts beyond the range of whole pence and zeros with a minus sign are
worked out exactly by `money.Wide`, which follows the rules of floating point for
them.
