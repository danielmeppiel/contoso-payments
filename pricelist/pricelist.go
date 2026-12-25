// Package pricelist knows what things cost when the order doesn't say so.
package pricelist

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"

	"harbour/exact"
	"harbour/money"
)

// standard is the printed list. Small goods are priced by the hundred or by the
// thousand. An article may have several rows: the price depends on how much is ordered.
const standard = `code;name;from;price;per;tax
ROPE08;Rope, 8 mm;0;1.85;1;S
ROPE12;Rope, 12 mm;0;3.20;1;S
ROPE12;Rope, 12 mm;100;2.95;1;S
ROPE12;Rope, 12 mm;500;2.725;1;S
CHAIN;Anchor chain, metre;0;14.60;1;S
SCREW4;Brass screw, 4 mm;0;1.85;100;S
SCREW4;Brass screw, 4 mm;1000;16.50;1000;S
NAIL;Copper nail;0;4.75;1000;S
RIVET;Copper rivet;0;3.60;100;S
OIL;Lamp oil, litre;0;7.95;1;R
WICK;Lamp wick;0;12.40;100;R
COAL;Steam coal, kilo;0;0.385;1;R
COAL;Steam coal, kilo;250;0.3625;1;R
CHART;Sea chart;0;12.60;1;Z
ALMANAC;Nautical almanac;0;24.00;1;Z
HOIST;Hire of a hoist, hour;0;18.50;1;F
VARNISH;Boat varnish, litre;0;21.35;1;S
CLOTH;Sail cloth, metre;0;8.80;1;S
CLOTH;Sail cloth, metre;50;8.15;1;S
`

// Entry is one row of the list.
type Entry struct {
	Code, Name string
	From       exact.Number // the smallest quantity that gets this price
	Price      exact.Number // in pounds, may have parts of a penny
	Per        exact.Number // how many pieces the price is for
	Tax        string
}

// For is what a quantity costs, in exact pounds.
func (e Entry) For(quantity exact.Number) exact.Number {
	return e.Price.Times(quantity).Over(e.Per)
}

// List is a whole price list.
type List []Entry

// Read reads a price list. The first row holds the titles.
func Read(r io.Reader) (List, error) {
	in := csv.NewReader(r)
	in.Comma = ';'
	in.FieldsPerRecord = 6
	rows, err := in.ReadAll()
	if err != nil {
		return nil, err
	}
	var list List
	for i, row := range rows {
		if i == 0 {
			continue
		}
		e := Entry{Code: row[0], Name: row[1], Tax: row[5]}
		if e.From, err = exact.Parse(row[2]); err != nil {
			return nil, fmt.Errorf("price list, row %d: %v", i+1, err)
		}
		if e.Price, err = money.ParsePrice(row[3]); err != nil {
			return nil, fmt.Errorf("price list, row %d: %v", i+1, err)
		}
		if e.Per, err = exact.Parse(row[4]); err != nil || e.Per.Sign() <= 0 {
			return nil, fmt.Errorf("price list, row %d: bad unit %q", i+1, row[4])
		}
		list = append(list, e)
	}
	return list, nil
}

// Standard is the list that is built into the program.
func Standard() List {
	list, err := Read(strings.NewReader(standard))
	if err != nil {
		panic(err)
	}
	return list
}

// Find looks up an article for a quantity such as 120 or 0.5.
func (l List) Find(code string, quantity float64) (Entry, bool) {
	return l.FindExact(code, exact.FromFloat(quantity))
}

// FindExact looks up an article. The row with the largest quantity that is reached wins.
func (l List) FindExact(code string, quantity exact.Number) (Entry, bool) {
	var best Entry
	found := false
	for _, e := range l {
		if e.Code != strings.ToUpper(code) {
			continue
		}
		if !found || (quantity.Cmp(e.From) >= 0 && e.From.Cmp(best.From) >= 0) {
			best, found = e, true
		}
	}
	return best, found
}
