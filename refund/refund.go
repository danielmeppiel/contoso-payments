// Package refund works out what a customer gets back for returned items.
package refund

import (
	"harbour/invoice"
	"harbour/money"
)

// Line is one returned item.
type Line struct {
	Name             string
	Quantity         float64
	Net, Tax, Amount money.Amount
}

// Note is a credit note: what we owe the customer.
type Note struct {
	Number          string
	Lines           []Line
	Net, Tax, Gross money.Amount
}

// For makes the credit note for an invoice. Lines that don't exist are skipped, and
// so are corrections, which have a negative quantity. Nobody returns more than he
// got. Carriage isn't paid back.
func For(inv invoice.Invoice) Note {
	note := Note{Number: "C" + inv.Order.Number}
	for _, r := range inv.Order.Returned {
		if r.Line < 1 || r.Line > len(inv.Lines) {
			continue
		}
		l := inv.Lines[r.Line-1]
		if l.Quantity <= 0 {
			continue
		}
		back := r.Quantity
		if back <= 0 || back > l.Quantity {
			back = l.Quantity
		}
		line := Line{Name: l.Name, Quantity: back}
		line.Net = l.Net.Share(back, l.Quantity)
		line.Tax = l.Tax.Share(back, l.Quantity)
		line.Amount = line.Net + line.Tax
		note.Lines = append(note.Lines, line)
		note.Net += line.Net
		note.Tax += line.Tax
	}
	note.Gross = note.Net + note.Tax
	return note
}
