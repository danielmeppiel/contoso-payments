// Package statement prints what the customer gets by post. The printer needs these columns.
package statement

import (
	"fmt"
	"strings"

	"harbour/invoice"
	"harbour/money"
	"harbour/refund"
)

func column(a money.Amount) string { return fmt.Sprintf("%12s", a) }

// signed prints a zero that was worked out from a negative amount as -0.00, as the
// statement always has done.
func signed(a money.Amount, negative bool) string {
	if a == 0 && negative {
		return fmt.Sprintf("%12s", "-0.00")
	}
	return column(a)
}

// Print writes the statement.
func Print(inv invoice.Invoice) (string, error) {
	var b strings.Builder
	fmt.Fprintf(&b, "HARBOUR SUPPLIES        Invoice %s\n%s\n\n", inv.Order.Number, inv.Order.Customer)
	for i, l := range inv.Lines {
		fmt.Fprintf(&b, "%2d %-20.20s %8.3f %s %s\n", i+1, l.Name, l.Quantity, column(l.Net), signed(l.Tax, l.Net < 0))
	}
	fmt.Fprintf(&b, "%-33s%s %s\n", "", column(inv.Net), column(inv.Tax))
	fmt.Fprintf(&b, "%-46s%s\n", "TOTAL", column(inv.Gross))
	back, total := refund.For(inv)
	for _, l := range back {
		fmt.Fprintf(&b, "RETURNED %-37.37s%s\n", l.Name, signed(l.Amount, true))
	}
	paid := money.Amount(0)
	if inv.Order.Paid != "" {
		var err error
		if paid, err = money.Parse(inv.Order.Paid); err != nil {
			return "", err
		}
	}
	due := inv.Gross + total - paid
	fmt.Fprintf(&b, "%-46s%s\n", "PAID", signed(paid, strings.HasPrefix(strings.TrimSpace(inv.Order.Paid), "-")))
	if due < 0 {
		fmt.Fprintf(&b, "%-46s%s\n", "WE OWE YOU", column(-due))
	} else {
		fmt.Fprintf(&b, "%-46s%s\n", "PLEASE PAY", column(due))
	}
	return b.String(), nil
}
