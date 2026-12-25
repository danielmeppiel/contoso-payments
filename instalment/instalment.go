// Package instalment lets a customer pay in monthly parts.
package instalment

import (
	"fmt"
	"strings"
	"time"

	"harbour/money"
)

// Part is one instalment, and what is left to pay after it.
type Part struct {
	Day          time.Time
	Amount, Left money.Amount
}

// Plan is an agreement.
type Plan struct {
	Amount, Charge, Total money.Amount
	Parts                 []Part
}

const (
	longest  = 36               // months
	free     = 6                // months without a charge
	percent  = 2.5              // the charge for more months
	smallest = money.Amount(10) // less isn't worth the stamp
)

// Make splits an amount into monthly parts. The first is due on the start day.
func Make(a money.Amount, months int, start time.Time) (Plan, error) {
	p := Plan{Amount: a}
	if !a.AtLeast(0.01) || !a.Sane() {
		return p, fmt.Errorf("no plan for %s", a)
	}
	if months < 1 || months > longest {
		return p, fmt.Errorf("no plan for %d months", months)
	}
	if months > free {
		p.Charge = a.Times(percent / 100)
	}
	p.Total = a + p.Charge
	each := p.Total.Share(1, float64(months))
	if !each.AtLeast(smallest) {
		return p, fmt.Errorf("instalments below %s", smallest)
	}
	left := p.Total
	for i := 0; i < months; i++ {
		left -= each
		p.Parts = append(p.Parts, Part{Day: start.AddDate(0, i, 0), Amount: each, Left: left})
	}
	return p, nil
}

// Print writes the letter that the customer signs.
func Print(customer string, p Plan) string {
	var b strings.Builder
	fmt.Fprintf(&b, "HARBOUR SUPPLIES        Payment plan\n%s\n\n", customer)
	fmt.Fprintf(&b, "%-20s%12s\n", "AMOUNT", p.Amount)
	if p.Charge != 0 {
		fmt.Fprintf(&b, "%-20s%12s\n", "CHARGE", p.Charge)
	}
	fmt.Fprintf(&b, "%-20s%12s\n\n", "TOTAL", p.Total)
	for i, part := range p.Parts {
		fmt.Fprintf(&b, "%2d  %-16s%12s %12s\n", i+1, part.Day.Format("2 Jan 2006"), part.Amount, part.Left)
	}
	return b.String()
}
