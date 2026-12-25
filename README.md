# Harbour Supplies billing

A made-up legacy program. It was written in 2011. It keeps money in whole pence. Prices,
costs, quantities, percentages and rates count exactly as they are written. Where an
amount has to be rounded, exactly half a penny goes to the even penny: 1.005 becomes
1.00, and 1.015 becomes 1.02.

The commands read JSON or CSV from standard input and print text:

    go run ./cmd/bill < examples/order-1041.json        # an invoice and its ledger lines
    go run ./cmd/account < examples/account-m12.json    # a monthly statement
    cat open.csv bank.txt | go run ./cmd/receipts       # payments and open invoices
    go run ./cmd/plan < plan.json                       # paying in monthly parts
    go run ./cmd/stock 2011-12-31 < stock.csv           # what the goods are worth
    go run ./cmd/period tax 2011-2 < ledger.csv         # also: commission, year

Customers get the invoices, statements and plans by post, on forms with fixed columns.
Accounting imports the ledger lines, and the reports read them again. The comment at
the top of each package describes its input.

This line exists only in the test of the approval.
