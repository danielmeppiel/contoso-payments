// Command bill reads one order as JSON and prints the statement, then the ledger line.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"harbour/invoice"
	"harbour/ledger"
	"harbour/statement"
)

func main() {
	var order invoice.Order
	err := json.NewDecoder(os.Stdin).Decode(&order)
	if err == nil {
		var inv invoice.Invoice
		if inv, err = invoice.Make(order); err == nil {
			var text string
			if text, err = statement.Print(inv); err == nil {
				fmt.Print(text, "\n", ledger.Entry(inv))
				return
			}
		}
	}
	fmt.Fprintln(os.Stderr, "bill:", err)
	os.Exit(1)
}
