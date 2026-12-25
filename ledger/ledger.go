// Package ledger writes the line that accounting imports. Do not change its form.
package ledger

import (
	"fmt"
	"strings"

	"harbour/invoice"
	"harbour/money"
	"harbour/refund"
)

// plain has no separators and a comma as the decimal sign: accounting's import wants that.
func plain(a money.Amount) string {
	negative, pounds, pence := a.Parts()
	sign := ""
	if negative {
		sign = "-"
	}
	return fmt.Sprintf("%s%d,%02d", sign, pounds, pence)
}

// Entry writes number;net;tax;gross;refunds.
func Entry(inv invoice.Invoice) string {
	_, back := refund.For(inv)
	fields := []string{inv.Order.Number, plain(inv.Net), plain(inv.Tax), plain(inv.Gross), plain(back)}
	return strings.Join(fields, ";") + "\n"
}
