// Package invoice turns an order into lines and totals.
package invoice

import (
	"errors"
	"fmt"
	"math/big"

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

// Make works out an invoice. Each line's net amount is worked out exactly and rounded
// to a whole penny; its tax comes from the rounded net and is rounded too. Totals add
// up the rounded lines.
func Make(o Order) (Invoice, error) {
	inv := Invoice{Order: o}
	for _, it := range o.Items {
		price, err := money.Exact(it.Price)
		if err != nil {
			return inv, err
		}
		exact := new(big.Rat).Mul(price, money.Decimal(it.Quantity))
		net, err := money.Round(discount.VolumeExact(discount.PercentExact(exact, it.Discount)))
		if err != nil {
			return inv, fmt.Errorf("%s: %v", it.Name, err)
		}
		line := Line{Name: it.Name, Quantity: it.Quantity, Net: net, Tax: tax.On(net, it.Tax)}
		inv.Lines = append(inv.Lines, line)
		if inv.Net, err = add(inv.Net, line.Net); err != nil {
			return inv, err
		}
		if inv.Tax, err = add(inv.Tax, line.Tax); err != nil {
			return inv, err
		}
	}
	var err error
	inv.Gross, err = add(inv.Net, inv.Tax)
	return inv, err
}

var errRange = errors.New("total out of range")

func add(a, b money.Amount) (money.Amount, error) {
	c := a + b
	if (b > 0 && c < a) || (b < 0 && c > a) {
		return 0, errRange
	}
	return c, nil
}
