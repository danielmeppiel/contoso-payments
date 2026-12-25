// Package stock says what the goods in the shed are worth. Goods that came in first
// go out first, so what is left has the price of the latest deliveries.
package stock

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"harbour/currency"
	"harbour/exact"
	"harbour/money"
)

type delivery struct {
	day      time.Time
	quantity exact.Number
	cost     exact.Number // for one piece, in the supplier's money
	rate     exact.Number
}

// Item is one kind of goods.
type Item struct {
	Code, Name string
	deliveries []delivery
	counted    exact.Number
	isCounted  bool
}

// Goods that nobody has bought more of for years are worth less.
const (
	slowYears, slowPercent = 2, 50
	deadYears, deadPercent = 4, 10
)

func quantity(s string) (exact.Number, error) {
	q, err := exact.Parse(s)
	if f := q.Float(); err != nil || f < 0 || f > 1e6 {
		return q, fmt.Errorf("bad quantity %q", s)
	}
	return q, nil
}

func readDelivery(f []string) (delivery, error) {
	var d delivery
	var err error
	if d.day, err = time.Parse("2006-01-02", f[3]); err != nil {
		return d, fmt.Errorf("bad date %q", f[3])
	}
	if d.quantity, err = quantity(f[4]); err != nil {
		return d, err
	}
	if d.cost, err = money.ParsePrice(f[5]); err != nil {
		return d, err
	}
	d.rate, err = currency.Rate(f[6], exact.Number{})
	return d, err
}

// Read reads deliveries and counts:
//
//	D;ROPE12;Rope, 12 mm;2011-03-01;200;1.95;GBP
//	C;ROPE12;140
func Read(r io.Reader) ([]*Item, error) {
	var items []*Item
	known := map[string]*Item{}
	in := bufio.NewScanner(r)
	for n := 1; in.Scan(); n++ {
		text := strings.TrimSpace(in.Text())
		if text == "" {
			continue
		}
		f := strings.Split(text, ";")
		switch {
		case f[0] == "D" && len(f) == 7:
			d, err := readDelivery(f)
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", n, err)
			}
			item := known[f[1]]
			if item == nil {
				item = &Item{Code: f[1], Name: f[2]}
				known[f[1]] = item
				items = append(items, item)
			}
			item.deliveries = append(item.deliveries, d)
		case f[0] == "C" && len(f) == 3:
			item := known[f[1]]
			if item == nil {
				return nil, fmt.Errorf("line %d: %s was never delivered", n, f[1])
			}
			q, err := quantity(f[2])
			if err != nil {
				return nil, fmt.Errorf("line %d: %v", n, err)
			}
			item.counted, item.isCounted = q, true
		default:
			return nil, fmt.Errorf("line %d: can't read %q", n, text)
		}
	}
	for _, item := range items {
		d := item.deliveries
		sort.SliceStable(d, func(i, j int) bool { return d[i].day.Before(d[j].day) })
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].Code < items[j].Code })
	return items, in.Err()
}

// Value is what an item is worth on a day. If more was counted than was ever
// delivered, the rest has the oldest price, and short is true. The value is rounded once,
// at the end.
func (it *Item) Value(day time.Time) (value money.Amount, short bool) {
	var pounds exact.Number
	left := it.counted
	for i := len(it.deliveries) - 1; i >= 0 && left.Sign() > 0; i-- {
		d := it.deliveries[i]
		take := left
		if d.quantity.Cmp(left) < 0 {
			take = d.quantity
		}
		pounds = pounds.Plus(currency.ToPounds(d.cost.Times(take), d.rate))
		left = left.Minus(take)
	}
	if left.Sign() > 0 {
		d := it.deliveries[0]
		pounds = pounds.Plus(currency.ToPounds(d.cost.Times(left), d.rate))
		short = true
	}
	latest := it.deliveries[len(it.deliveries)-1].day
	switch {
	case latest.AddDate(deadYears, 0, 0).Before(day):
		pounds = pounds.Percent(exact.Of(deadPercent))
	case latest.AddDate(slowYears, 0, 0).Before(day):
		pounds = pounds.Percent(exact.Of(slowPercent))
	}
	return money.Round(pounds), short
}

// Print lists the stock on a day. A star means that the count can't be right.
func Print(items []*Item, day time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "STOCK ON %s\n\n", strings.ToUpper(day.Format("2 January 2006")))
	var total money.Amount
	for _, it := range items {
		if !it.isCounted {
			fmt.Fprintf(&b, "%-10.10s%-24.24s NOT COUNTED\n", it.Code, it.Name)
			continue
		}
		value, short := it.Value(day)
		star := ""
		if short {
			star = " *"
		}
		fmt.Fprintf(&b, "%-10.10s%-24.24s%12.3f%14s%s\n", it.Code, it.Name, it.counted.Float(), value, star)
		total += value
	}
	fmt.Fprintf(&b, "%-46s%14s\n", "TOTAL", total)
	return b.String()
}
