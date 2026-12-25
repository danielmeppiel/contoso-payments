// Package statement prints what customers get by post. The printer needs these columns.
package statement

import (
	"fmt"
	"strings"

	"harbour/cheque"
	"harbour/currency"
	"harbour/invoice"
	"harbour/money"
	"harbour/refund"
)

func column(a money.Amount) string { return fmt.Sprintf("%12s", a) }

// total is a line with one amount, below the last column.
func total(b *strings.Builder, label string, a money.Amount) {
	fmt.Fprintf(b, "%-47s%s\n", label, column(a))
}

// Invoice prints an invoice with everything that was returned and paid.
func Invoice(inv invoice.Invoice, note refund.Note) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-24s%-24sInvoice %s\n", "HARBOUR SUPPLIES", inv.Day.Format("2 January 2006"), inv.Order.Number)
	fmt.Fprintf(&b, "%s\n\n", inv.Order.Customer)
	for i, l := range inv.Lines {
		fmt.Fprintf(&b, "%2d %-20.20s %9.3f %s %s\n", i+1, l.Name, l.Quantity.Float(), column(l.Net), column(l.Tax))
	}
	if inv.Carriage != 0 {
		fmt.Fprintf(&b, "%-34s%s %s\n", "   Carriage", column(inv.Carriage), column(inv.CarriageTax))
	}
	fmt.Fprintf(&b, "%-34s%s %s\n", "", column(inv.Net), column(inv.Tax))
	total(&b, "TOTAL", inv.Gross)
	for _, l := range note.Lines {
		fmt.Fprintf(&b, "RETURNED %-27.27s %9.3f %s\n", l.Name, l.Quantity.Float(), column(-l.Amount))
	}
	total(&b, "PAID", inv.Paid)
	due := inv.Gross - note.Gross - inv.Paid
	if due < 0 {
		total(&b, "WE OWE YOU", -due)
		fmt.Fprintf(&b, "Cheque: %s\n", cheque.Words(-due))
		return b.String()
	}
	total(&b, "PLEASE PAY", due)
	if inv.Rate.Sign() != 0 {
		label := fmt.Sprintf("OR IN %s, AT %v", inv.Order.Currency, inv.Rate.Float())
		foreign := currency.FromPounds(due, inv.Rate, inv.Order.Currency)
		fmt.Fprintf(&b, "%-47s%12s\n", label, foreign)
	}
	return b.String()
}
