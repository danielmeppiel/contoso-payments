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

// Line is one line of an invoice.
type Line struct {
	Name     string
	Quantity float64
	Net, Tax money.Amount
}

// Invoice is the result.
type Invoice struct {
	Order           Order
	Lines           []Line
	Net, Tax, Gross money.Amount
}

// Make works out an invoice.
func Make(o Order) (Invoice, error) {
	inv := Invoice{Order: o}
	for _, it := range o.Items {
		price, err := money.Parse(it.Price)
		if err != nil {
			return inv, err
		}
		net := discount.Volume(discount.Percent(price.Times(it.Quantity), it.Discount))
		line := Line{Name: it.Name, Quantity: it.Quantity, Net: net, Tax: tax.On(net, it.Tax)}
		inv.Lines = append(inv.Lines, line)
		inv.Net += line.Net
		inv.Tax += line.Tax
	}
	inv.Gross = inv.Net + inv.Tax
	return inv, nil
}
