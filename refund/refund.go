// Package refund works out what a customer gets back for returned items.
package refund

import (
	"harbour/exact"
	"harbour/invoice"
	"harbour/money"
	"harbour/tax"
)

// Line is one returned item.
type Line struct {
	Name             string
	Quantity         exact.Number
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
// got. Carriage isn't paid back. The net amount is a share of what the line came to,
// and the tax is worked out from that.
func For(inv invoice.Invoice) Note {
	note := Note{Number: "C" + inv.Order.Number}
	for _, r := range inv.Order.Returned {
		if r.Line < 1 || r.Line > len(inv.Lines) {
			continue
		}
		l := inv.Lines[r.Line-1]
		if l.Quantity.Sign() <= 0 {
			continue
		}
		back := r.Exact()
		if back.Sign() <= 0 || back.Cmp(l.Quantity) > 0 {
			back = l.Quantity
		}
		line := Line{Name: l.Name, Quantity: back}
		line.Net = money.Round(l.Net.Exact().Times(back).Over(l.Quantity))
		line.Tax = tax.On(line.Net, l.TaxCode, inv.Day)
		line.Amount = line.Net + line.Tax
		note.Lines = append(note.Lines, line)
		note.Net += line.Net
		note.Tax += line.Tax
	}
	note.Gross = note.Net + note.Tax
	return note
}
