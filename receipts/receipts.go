// Package receipts matches the bank's payments with open invoices.
package receipts

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"harbour/bank"
	"harbour/money"
)

// Open is an invoice that waits for its money. Left is what is still missing.
type Open struct {
	Number, Account string
	Day             time.Time
	Amount, Left    money.Amount
}

// small is a difference that nobody writes a letter about: up to five pence. The
// other half a penny is room for the machine's own mistakes.
const small = 0.055

// Book has the open invoices, and what became of the payments.
type Book struct {
	Open []*Open

	log                                   strings.Builder
	received, matched, unknown, onAccount money.Amount
	paidOut, writtenOff                   money.Amount
}

// ReadOpen reads lines like 1041;M12;2011-05-03;1,094.31.
func ReadOpen(lines []string) (*Book, error) {
	b := &Book{}
	for i, text := range lines {
		if strings.TrimSpace(text) == "" {
			continue
		}
		f := strings.Split(text, ";")
		if len(f) != 4 {
			return nil, fmt.Errorf("open invoices, line %d: %d fields", i+1, len(f))
		}
		o := &Open{Number: f[0], Account: f[1]}
		var err error
		if o.Day, err = time.Parse("2006-01-02", f[2]); err != nil {
			return nil, fmt.Errorf("open invoices, line %d: bad date %q", i+1, f[2])
		}
		if o.Amount, err = money.Parse(f[3]); err != nil {
			return nil, fmt.Errorf("open invoices, line %d: %v", i+1, err)
		}
		o.Left = o.Amount
		b.Open = append(b.Open, o)
	}
	sort.SliceStable(b.Open, func(i, j int) bool { return b.Open[i].Day.Before(b.Open[j].Day) })
	return b, nil
}

// find looks for an invoice number in the payer's text, and then for the oldest
// invoice that is open with exactly this amount.
func (b *Book) find(p bank.Payment) *Open {
	between := func(r rune) bool { return strings.ContainsRune(" ,/.:", r) }
	for _, word := range strings.FieldsFunc(p.Text, between) {
		for _, o := range b.Open {
			if o.Number == word && !o.Left.Zero() {
				return o
			}
		}
	}
	for _, o := range b.Open {
		if !o.Left.Zero() && (o.Left - p.Amount).Zero() {
			return o
		}
	}
	return nil
}

func (b *Book) note(p bank.Payment, a money.Amount, what string) {
	fmt.Fprintf(&b.log, "%-8s%12s  %s\n", p.Day.Format("02 Jan"), a, what)
}

// pay uses money for one invoice and returns what remains of it.
func (b *Book) pay(p bank.Payment, o *Open, a money.Amount) money.Amount {
	missing := o.Left - a
	switch {
	case missing > -small && missing < small:
		b.note(p, a, o.Number+" PAID")
		if !missing.Zero() {
			b.note(p, missing, o.Number+" WRITTEN OFF")
		}
		b.writtenOff += missing
		b.matched += a
		o.Left = 0
		return 0
	case missing > 0:
		b.note(p, a, o.Number+" PART PAID")
		b.matched += a
		o.Left = missing
		return 0
	}
	b.note(p, o.Left, o.Number+" PAID")
	b.matched += o.Left
	o.Left = 0
	return -missing
}

// Take books one payment. What is too much for one invoice goes to the oldest
// others of the same account, and then stays on the account.
func (b *Book) Take(p bank.Payment) {
	if p.Amount < 0 {
		b.paidOut -= p.Amount
		b.note(p, p.Amount, "PAID OUT: "+p.Text)
		return
	}
	b.received += p.Amount
	first := b.find(p)
	if first == nil {
		b.unknown += p.Amount
		b.note(p, p.Amount, "UNKNOWN: "+p.Text)
		return
	}
	rest := b.pay(p, first, p.Amount)
	for _, o := range b.Open {
		if rest.Zero() {
			return
		}
		if o.Account == first.Account && !o.Left.Zero() {
			rest = b.pay(p, o, rest)
		}
	}
	if !rest.Zero() {
		b.onAccount += rest
		b.note(p, rest, "ON ACCOUNT "+first.Account)
	}
}

// Print writes what happened, what is still open, and the totals.
func (b *Book) Print() string {
	out := b.log.String() + "\nSTILL OPEN\n"
	var open money.Amount
	for _, o := range b.Open {
		if !o.Left.Zero() {
			open += o.Left
			out += fmt.Sprintf("%-10s%-10s%-12s%12s\n", o.Number, o.Account, o.Day.Format("2006-01-02"), o.Left)
		}
	}
	out += "\n"
	for _, t := range []struct {
		label string
		a     money.Amount
	}{
		{"RECEIVED", b.received}, {"MATCHED", b.matched}, {"ON ACCOUNT", b.onAccount},
		{"UNKNOWN", b.unknown}, {"WRITTEN OFF", b.writtenOff}, {"PAID OUT", b.paidOut}, {"OPEN", open},
	} {
		out += fmt.Sprintf("%-32s%12s\n", t.label, t.a)
	}
	return out
}
