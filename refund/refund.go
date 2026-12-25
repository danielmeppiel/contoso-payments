// Package refund works out what a customer gets back for returned items.
package refund

import (
	"harbour/invoice"
	"harbour/money"
)

// Line is one returned item, as a negative amount. An amount that whole pence can't
// hold is 0 in Amount; Wide still has it.
type Line struct {
	Name   string
	Amount money.Amount
	wide   *money.Wide
}

// Wide returns the amount of the line, also when it does not fit in Amount.
func (l Line) Wide() money.Wide {
	if l.wide != nil {
		return *l.wide
	}
	return money.WideOf(l.Amount)
}

// For lists the refunds of an invoice. Positions count from 1; unknown ones are skipped.
// A total that whole pence can't hold is 0; ForWide has it.
func For(inv invoice.Invoice) ([]Line, money.Amount) {
	lines, total := ForWide(inv)
	a, _ := total.Amount()
	return lines, a
}

// ForWide is For with a total of any size.
func ForWide(inv invoice.Invoice) ([]Line, money.Wide) {
	var lines []Line
	var total money.Wide
	for _, n := range inv.Order.Returned {
		if n < 1 || n > len(inv.Lines) {
			continue
		}
		l := inv.Lines[n-1]
		back := l.NetWide().Add(l.TaxWide()).Neg()
		line := Line{Name: l.Name}
		line.Amount, _ = back.Amount()
		if !back.Exact() {
			line.wide = &back
		}
		lines = append(lines, line)
		total = total.Add(back)
	}
	return lines, total
}
