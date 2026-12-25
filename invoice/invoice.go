// Package invoice turns an order into lines and totals.
package invoice

import (
	"encoding/json"
	"fmt"
	"math"
	"time"

	"harbour/currency"
	"harbour/discount"
	"harbour/exact"
	"harbour/money"
	"harbour/pricelist"
	"harbour/tax"
)

// Item is one position of an order. Quantity may be a weight in kilos. Without a
// price, the price list is asked.
type Item struct {
	Code     string       `json:"code"`
	Name     string       `json:"name"`
	Quantity float64      `json:"quantity"` // Exact is what counts
	Price    string       `json:"price"`
	Tax      string       `json:"tax"`
	Discount exact.Number `json:"discount"`

	written exact.Number
}

// Return says that something came back. Lines count from 1. Without a quantity,
// it was the whole line.
type Return struct {
	Line     int     `json:"line"`
	Quantity float64 `json:"quantity"` // Exact is what counts

	written exact.Number
}

// Exact is the quantity as it was written.
func (it Item) Exact() exact.Number { return quantity(it.Quantity, it.written) }

// Exact is the quantity as it was written.
func (r Return) Exact() exact.Number { return quantity(r.Quantity, r.written) }

// quantity prefers what was read, which may have more digits than f can hold. An order
// that was made in the program only has f.
func quantity(f float64, written exact.Number) exact.Number {
	if written.Float() == f {
		return written
	}
	return exact.FromFloat(f)
}

// UnmarshalJSON reads an item and keeps its quantity as it is written.
func (it *Item) UnmarshalJSON(text []byte) error {
	type plain Item
	in := struct {
		*plain
		Quantity exact.Number `json:"quantity"`
	}{(*plain)(it), it.Exact()}
	err := json.Unmarshal(text, &in)
	it.Quantity, it.written = in.Quantity.Float(), in.Quantity
	return err
}

// UnmarshalJSON reads a return and keeps its quantity as it is written.
func (r *Return) UnmarshalJSON(text []byte) error {
	type plain Return
	in := struct {
		*plain
		Quantity exact.Number `json:"quantity"`
	}{(*plain)(r), r.Exact()}
	err := json.Unmarshal(text, &in)
	r.Quantity, r.written = in.Quantity.Float(), in.Quantity
	return err
}

// Order is what the order system sends.
type Order struct {
	Number    string       `json:"number"`
	Date      string       `json:"date"`
	Account   string       `json:"account"`
	Customer  string       `json:"customer"`
	Class     string       `json:"class"`
	Agent     string       `json:"agent"`
	Currency  string       `json:"currency"`
	Rate      exact.Number `json:"rate"`
	Collected bool         `json:"collected"`
	Items     []Item       `json:"items"`
	Returned  []Return     `json:"returned"`
	Paid      string       `json:"paid"`
}

// Line is one line of an invoice. Net is rounded after all discounts, and Tax is worked
// out from that and rounded too.
type Line struct {
	Name     string
	Quantity exact.Number
	TaxCode  string
	Net, Tax money.Amount
}

// Invoice is the result. Net and Tax include the carriage.
type Invoice struct {
	Order                 Order
	Day                   time.Time
	Lines                 []Line
	Carriage, CarriageTax money.Amount
	Net, Tax, Gross       money.Amount
	Paid                  money.Amount
	Rate                  exact.Number // foreign money for one pound, or 0
}

// We carry for nothing from this amount. Below, we charge.
const (
	carriageFree   money.Amount = 50_00
	carriageCharge money.Amount = 4_95
)

// Make works out an invoice.
func Make(o Order) (Invoice, error) {
	inv := Invoice{Order: o}
	var err error
	if inv.Day, err = time.Parse("2006-01-02", o.Date); err != nil {
		return inv, fmt.Errorf("order %s: bad date %q", o.Number, o.Date)
	}
	list := pricelist.Standard()
	for i, it := range o.Items {
		line, err := makeLine(list, it, o.Class, inv.Day)
		if err != nil {
			return inv, fmt.Errorf("order %s, item %d: %v", o.Number, i+1, err)
		}
		inv.Lines = append(inv.Lines, line)
		inv.Net += line.Net
		inv.Tax += line.Tax
	}
	if !o.Collected && inv.Net > 0 && inv.Net < carriageFree {
		inv.Carriage = carriageCharge
		inv.CarriageTax = tax.On(inv.Carriage, "S", inv.Day)
		inv.Net += inv.Carriage
		inv.Tax += inv.CarriageTax
	}
	inv.Gross = inv.Net + inv.Tax
	if o.Paid != "" {
		if inv.Paid, err = money.Parse(o.Paid); err != nil {
			return inv, fmt.Errorf("order %s: paid: %v", o.Number, err)
		}
	}
	if inv.Rate, err = currency.Rate(o.Currency, o.Rate); err != nil {
		return inv, fmt.Errorf("order %s: %v", o.Number, err)
	}
	return inv, nil
}

func makeLine(list pricelist.List, it Item, class string, day time.Time) (Line, error) {
	quantity := it.Exact()
	line := Line{Name: it.Name, Quantity: quantity, TaxCode: it.Tax}
	if math.Abs(it.Quantity) > 99999.999 {
		return line, fmt.Errorf("quantity %v doesn't fit the form", it.Quantity)
	}
	if percent := it.Discount.Float(); percent < 0 || percent > 100 {
		return line, fmt.Errorf("discount of %v percent", percent)
	}
	var full exact.Number // in pounds, not rounded yet
	if it.Price != "" {
		price, err := money.ParsePrice(it.Price)
		if err != nil {
			return line, err
		}
		if price.Float() < 0 {
			return line, fmt.Errorf("negative price %s", it.Price)
		}
		full = price.Times(quantity)
	} else {
		entry, ok := list.FindExact(it.Code, quantity)
		if !ok {
			return line, fmt.Errorf("no price for %q", it.Code)
		}
		full = entry.For(quantity)
		if line.Name == "" {
			line.Name = entry.Name
		}
		if line.TaxCode == "" {
			line.TaxCode = entry.Tax
		}
	}
	line.Net = money.Round(discount.All(full, it.Discount, class))
	line.Tax = tax.On(line.Net, line.TaxCode, day)
	return line, nil
}
