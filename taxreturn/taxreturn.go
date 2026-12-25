// Package taxreturn fills in the quarterly tax return.
package taxreturn

import (
	"fmt"
	"math"
	"time"

	"harbour/ledger"
	"harbour/money"
)

// Return has the boxes of the form.
type Return struct {
	SalesTax, PurchaseTax money.Amount // boxes 1 and 4
	Sales, Purchases      money.Amount // boxes 6 and 7, without tax
}

// Quarter names the quarter of a day: 2011-2.
func Quarter(day time.Time) string {
	return fmt.Sprintf("%d-%d", day.Year(), (int(day.Month())+2)/3)
}

// Make adds up one quarter.
func Make(rows []ledger.Row, quarter string) Return {
	var r Return
	for _, row := range rows {
		if Quarter(row.Day) != quarter {
			continue
		}
		if row.Kind() == "P" {
			r.PurchaseTax += row.Tax
			r.Purchases += row.Net
		} else {
			r.SalesTax += row.Tax
			r.Sales += row.Net
		}
	}
	return r
}

// pounds is for the boxes without pence: the form says to round down. The little
// extra is there because 1,200 came out as 1,199 once.
func pounds(a money.Amount) string {
	return fmt.Sprintf("%.0f.00", math.Floor(float64(a)+0.0001))
}

// Print fills in the form.
func Print(r Return, quarter string) string {
	out := fmt.Sprintf("TAX RETURN %s\n\n", quarter)
	row := func(box int, label, value string) {
		out += fmt.Sprintf("%d  %-36s%14s\n", box, label, value)
	}
	row(1, "Tax due on sales", r.SalesTax.String())
	row(4, "Tax reclaimed on purchases", r.PurchaseTax.String())
	if net := r.SalesTax - r.PurchaseTax; net < 0 && !net.Zero() {
		row(5, "To be repaid to us", (-net).String())
	} else {
		row(5, "To pay", net.String())
	}
	row(6, "Sales without tax, whole pounds", pounds(r.Sales))
	row(7, "Purchases without tax, whole pounds", pounds(r.Purchases))
	return out
}
