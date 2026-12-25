// Package ledger writes the line that accounting imports. Do not change its form.
package ledger

import (
	"strings"

	"harbour/invoice"
	"harbour/money"
	"harbour/refund"
)

// plain has no separators and a comma as the decimal sign: accounting's import wants that.
func plain(a money.Wide) string { return a.Plain() }

// Entry writes number;net;tax;gross;refunds.
func Entry(inv invoice.Invoice) string {
	_, back := refund.ForWide(inv)
	fields := []string{inv.Order.Number, plain(inv.NetWide()), plain(inv.TaxWide()), plain(inv.GrossWide()), plain(back)}
	return strings.Join(fields, ";") + "\n"
}
