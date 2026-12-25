// Package instalment lets a customer pay in monthly parts.
package instalment

import (
	"fmt"
	"strings"
	"time"

	"harbour/exact"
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
	smallest = 10 * money.Pound // less isn't worth the stamp
)

// percent is the charge for more months.
var percent = exact.Ratio(25, 10)

// hair is what an instalment may miss the smallest one by, in pounds. It has always been
// that way, and only matters for amounts with parts of a penny.
var hair = exact.Ratio(1, 1000000)

// Make splits an amount into monthly parts. The first is due on the start day.
func Make(a money.Amount, months int, start time.Time) (Plan, error) {
	return MakeExact(a.Exact(), months, start)
}

// MakeExact is Make for a number of pounds as somebody wrote it. The plan is made for the
// rounded amount, but whether there is one depends on the number before any rounding.
func MakeExact(pounds exact.Number, months int, start time.Time) (Plan, error) {
	if pounds.Sign() <= 0 || !money.Sane(pounds) {
		return Plan{}, fmt.Errorf("no plan for %v", pounds.Float())
	}
	if months < 1 || months > longest {
		return Plan{}, fmt.Errorf("no plan for %d months", months)
	}
	each := pounds.Plus(charge(pounds, months)).Over(exact.Of(int64(months)))
	if each.Plus(hair).Cmp(smallest.Exact()) <= 0 {
		return Plan{}, fmt.Errorf("instalments below %s", smallest)
	}
	p := Plan{Amount: money.Round(pounds)}
	p.Charge = money.Round(charge(p.Amount.Exact(), months))
	p.Total = p.Amount + p.Charge
	part, left := p.Total/money.Amount(months), p.Total
	for i := 0; i < months; i++ {
		if i == months-1 {
			part = left // with the pennies that the others were cut down by
		}
		left -= part
		p.Parts = append(p.Parts, Part{Day: start.AddDate(0, i, 0), Amount: part, Left: left})
	}
	return p, nil
}

// charge is what so many months cost, in exact pounds.
func charge(pounds exact.Number, months int) exact.Number {
	if months <= free {
		return exact.Number{}
	}
	return pounds.Percent(percent)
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
