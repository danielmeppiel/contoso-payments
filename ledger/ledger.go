// Package ledger writes the lines that accounting imports, and reads them back for
// the reports. Do not change their form: number;date;account;agent;net;tax;gross.
//
// The first letter of the number tells what it is: C a credit note, P a purchase,
// K a day's takings at the counter. Everything else is an invoice.
package ledger

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"harbour/invoice"
	"harbour/money"
	"harbour/refund"
	"harbour/tax"
)

// Row is one line of the ledger.
type Row struct {
	Number, Account, Agent string
	Day                    time.Time
	Net, Tax, Gross        money.Amount
}

// Kind is C, P, K or I.
func (r Row) Kind() string {
	if r.Number != "" && strings.Contains("CPK", r.Number[:1]) {
		return r.Number[:1]
	}
	return "I"
}

// plain has no separators and a comma as the decimal sign: accounting's import wants that.
func plain(a money.Amount) string {
	return strings.Replace(fmt.Sprintf("%.2f", float64(a)), ".", ",", 1)
}

func line(number string, o invoice.Order, net, tax, gross money.Amount) string {
	fields := []string{number, o.Date, o.Account, o.Agent, plain(net), plain(tax), plain(gross)}
	return strings.Join(fields, ";") + "\n"
}

// Entry writes the line of an invoice.
func Entry(inv invoice.Invoice) string {
	return line(inv.Order.Number, inv.Order, inv.Net, inv.Tax, inv.Gross)
}

// Credit writes the line of a credit note, which is an invoice the other way round.
func Credit(inv invoice.Invoice, note refund.Note) string {
	return line(note.Number, inv.Order, -note.Net, -note.Tax, -note.Gross)
}

func amount(s string) (money.Amount, error) {
	if len(s) < 4 || s[len(s)-3] != ',' {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	f, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
	if err != nil || !money.Amount(f).Sane() {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	return money.Amount(f), nil
}

func parse(text string) (Row, error) {
	f := strings.Split(text, ";")
	if len(f) != 7 {
		return Row{}, fmt.Errorf("%d fields", len(f))
	}
	r := Row{Number: f[0], Account: f[2], Agent: f[3]}
	var err error
	if r.Day, err = time.Parse("2006-01-02", f[1]); err != nil {
		return r, fmt.Errorf("bad date %q", f[1])
	}
	if r.Gross, err = amount(f[6]); err != nil {
		return r, err
	}
	if r.Kind() == "K" && f[4] == "" && f[5] == "" { // the till only knows the gross
		r.Tax = tax.Within(r.Gross, "S", r.Day)
		r.Net = r.Gross - r.Tax
		return r, nil
	}
	if r.Net, err = amount(f[4]); err != nil {
		return r, err
	}
	if r.Tax, err = amount(f[5]); err != nil {
		return r, err
	}
	// Our own lines are a penny out now and then, so that much has to pass.
	if math.Abs(float64(r.Net+r.Tax-r.Gross)) > 0.015 {
		return r, fmt.Errorf("%s doesn't add up", r.Number)
	}
	return r, nil
}

// Read reads ledger lines. Empty lines don't count.
func Read(r io.Reader) ([]Row, error) {
	var rows []Row
	in := bufio.NewScanner(r)
	for n := 1; in.Scan(); n++ {
		text := strings.TrimSpace(in.Text())
		if text == "" {
			continue
		}
		row, err := parse(text)
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", n, err)
		}
		rows = append(rows, row)
	}
	return rows, in.Err()
}
