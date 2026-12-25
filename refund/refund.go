// Package refund works out what a customer gets back for returned items.
package refund

import (
	"harbour/invoice"
	"harbour/money"
)

// Line is one returned item, as a negative amount.
type Line struct {
	Name   string
	Amount money.Amount
}

// For lists the refunds of an invoice. Positions count from 1; unknown ones are skipped.
func For(inv invoice.Invoice) ([]Line, money.Amount) {
	var lines []Line
	var total money.Amount
	for _, n := range inv.Order.Returned {
		if n < 1 || n > len(inv.Lines) {
			continue
		}
		l := inv.Lines[n-1]
		back := (l.Net + l.Tax).Times(-1)
		lines = append(lines, Line{Name: l.Name, Amount: back})
		total += back
	}
	return lines, total
}
