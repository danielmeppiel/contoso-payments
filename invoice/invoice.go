// Package invoice turns an order into lines and totals.
package invoice

import (
	"harbour/discount"
	"harbour/money"
	"harbour/tax"
)

// Item is one position of an order. Quantity may be a weight in kilos.
type Item struct {
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Price    string  `json:"price"`
	Tax      string  `json:"tax"`
	Discount float64 `json:"discount"`
}

// Order is what the order system sends.
type Order struct {
	Number   string `json:"number"`
	Customer string `json:"customer"`
	Items    []Item `json:"items"`
	Returned []int  `json:"returned"`
	Paid     string `json:"paid"`
}

// Line is one line of an invoice. An amount that whole pence can't hold, such as
// NaN from an order, is 0 in Net or Tax; NetWide and TaxWide still have it, and
// also the sign of a zero.
type Line struct {
	Name     string
	Quantity float64
	Net, Tax money.Amount
	wide     *[2]money.Wide
}

// NetWide returns the net amount of the line, also when it does not fit in Net.
func (l Line) NetWide() money.Wide {
	if l.wide != nil {
		return l.wide[0]
	}
	return money.WideOf(l.Net)
}

// TaxWide returns the tax of the line, also when it does not fit in Tax.
func (l Line) TaxWide() money.Wide {
	if l.wide != nil {
		return l.wide[1]
	}
	return money.WideOf(l.Tax)
}

// Invoice is the result. Totals that whole pence can't hold are 0, as in Line.
type Invoice struct {
	Order           Order
	Lines           []Line
	Net, Tax, Gross money.Amount
	wide            *[3]money.Wide
}

// NetWide returns the net total, also when it does not fit in Net.
func (inv Invoice) NetWide() money.Wide { return inv.total(0, inv.Net) }

// TaxWide returns the total tax, also when it does not fit in Tax.
func (inv Invoice) TaxWide() money.Wide { return inv.total(1, inv.Tax) }

// GrossWide returns the gross total, also when it does not fit in Gross.
func (inv Invoice) GrossWide() money.Wide { return inv.total(2, inv.Gross) }

func (inv Invoice) total(i int, a money.Amount) money.Wide {
	if inv.wide != nil {
		return inv.wide[i]
	}
	return money.WideOf(a)
}

// fit puts amounts into whole pence and tells whether they all fitted as they are.
func fit(ws []money.Wide, as ...*money.Amount) bool {
	all := true
	for i, w := range ws {
		*as[i], _ = w.Amount()
		all = all && w.Exact()
	}
	return all
}

// Make works out an invoice. Each line's net amount is worked out exactly and rounded
// to a whole penny; its tax comes from the rounded net and is rounded too. Totals add
// up the rounded lines.
func Make(o Order) (Invoice, error) {
	inv := Invoice{Order: o}
	net, vat := money.Wide{}, money.Wide{}
	for _, it := range o.Items {
		price, err := money.ParseWide(it.Price)
		if err != nil {
			return inv, err
		}
		n := price.Times(money.Factor(it.Quantity))
		n = discount.VolumeWide(discount.PercentWide(n, it.Discount)).Round()
		t := tax.OnWide(n, it.Tax)
		line := Line{Name: it.Name, Quantity: it.Quantity}
		if ws := []money.Wide{n, t}; !fit(ws, &line.Net, &line.Tax) {
			line.wide = &[2]money.Wide{n, t}
		}
		inv.Lines = append(inv.Lines, line)
		net, vat = net.Add(n), vat.Add(t)
	}
	gross := net.Add(vat)
	if ws := []money.Wide{net, vat, gross}; !fit(ws, &inv.Net, &inv.Tax, &inv.Gross) {
		inv.wide = &[3]money.Wide{net, vat, gross}
	}
	return inv, nil
}
