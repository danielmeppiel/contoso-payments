// Package invoice turns an order into lines and totals.
package invoice

import (
	"fmt"
	"math"
	"time"

	"harbour/currency"
	"harbour/discount"
	"harbour/money"
	"harbour/pricelist"
	"harbour/tax"
)

// Item is one position of an order. Quantity may be a weight in kilos. Without a
// price, the price list is asked.
type Item struct {
	Code     string  `json:"code"`
	Name     string  `json:"name"`
	Quantity float64 `json:"quantity"`
	Price    string  `json:"price"`
	Tax      string  `json:"tax"`
	Discount float64 `json:"discount"`
}

// Return says that something came back. Lines count from 1. Without a quantity,
// it was the whole line.
type Return struct {
	Line     int     `json:"line"`
	Quantity float64 `json:"quantity"`
}

// Order is what the order system sends.
type Order struct {
	Number    string   `json:"number"`
	Date      string   `json:"date"`
	Account   string   `json:"account"`
	Customer  string   `json:"customer"`
	Class     string   `json:"class"`
	Agent     string   `json:"agent"`
	Currency  string   `json:"currency"`
	Rate      float64  `json:"rate"`
	Collected bool     `json:"collected"`
	Items     []Item   `json:"items"`
	Returned  []Return `json:"returned"`
	Paid      string   `json:"paid"`
}

// Line is one line of an invoice.
type Line struct {
	Name     string
	Quantity float64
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
	Rate                  float64 // foreign money for one pound, or 0
}

// We carry for nothing from this amount. Below, we charge.
const (
	carriageFree   money.Amount = 50
	carriageCharge money.Amount = 4.95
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
	if !o.Collected && inv.Net.AtLeast(0.01) && !inv.Net.AtLeast(carriageFree) {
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
	line := Line{Name: it.Name, Quantity: it.Quantity, TaxCode: it.Tax}
	if math.Abs(it.Quantity) > 99999.999 {
		return line, fmt.Errorf("quantity %v doesn't fit the form", it.Quantity)
	}
	if it.Discount < 0 || it.Discount > 100 {
		return line, fmt.Errorf("discount of %v percent", it.Discount)
	}
	var full money.Amount
	if it.Price != "" {
		price, err := money.Parse(it.Price)
		if err != nil {
			return line, err
		}
		if price < 0 {
			return line, fmt.Errorf("negative price %s", it.Price)
		}
		full = price.Times(it.Quantity)
	} else {
		entry, ok := list.Find(it.Code, it.Quantity)
		if !ok {
			return line, fmt.Errorf("no price for %q", it.Code)
		}
		full = entry.For(it.Quantity)
		if line.Name == "" {
			line.Name = entry.Name
		}
		if line.TaxCode == "" {
			line.TaxCode = entry.Tax
		}
	}
	line.Net = discount.All(full, it.Discount, class)
	line.Tax = tax.On(line.Net, line.TaxCode, day)
	return line, nil
}
