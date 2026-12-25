// Command bill reads one order as JSON and prints the invoice for the customer, then
// the lines for the ledger: the invoice and, if something came back, the credit note.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"harbour/invoice"
	"harbour/ledger"
	"harbour/refund"
	"harbour/statement"
)

func main() {
	var order invoice.Order
	if err := json.NewDecoder(os.Stdin).Decode(&order); err != nil {
		fail(err)
	}
	inv, err := invoice.Make(order)
	if err != nil {
		fail(err)
	}
	note := refund.For(inv)
	fmt.Print(statement.Invoice(inv, note), "\n", ledger.Entry(inv))
	if len(note.Lines) > 0 {
		fmt.Print(ledger.Credit(inv, note))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "bill:", err)
	os.Exit(1)
}
