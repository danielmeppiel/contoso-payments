package statement

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"harbour/interest"
	"harbour/money"
)

// Entry is something that happened: an invoice is positive, a payment negative.
type Entry struct {
	Date   string       `json:"date"`
	Text   string       `json:"text"`
	Amount money.Amount `json:"amount"`
}

// Overdue is an invoice that should have been paid.
type Overdue struct {
	Number string       `json:"number"`
	Due    string       `json:"due"`
	Amount money.Amount `json:"amount"`
}

// Account is what the monthly statement needs to know about a customer.
type Account struct {
	Account  string       `json:"account"`
	Customer string       `json:"customer"`
	Date     string       `json:"date"`
	Opening  money.Amount `json:"opening"`
	Entries  []Entry      `json:"entries"`
	Overdue  []Overdue    `json:"overdue"`
}

// perPage is how many entries fit on a page of the old form.
const perPage = 15

var ages = []struct {
	label string
	days  int
}{{"1-30", 30}, {"31-60", 60}, {"61-90", 90}, {"OVER 90", 1 << 30}}

// Monthly prints the statement of an account.
func Monthly(a Account) (string, error) {
	day, err := time.Parse("2006-01-02", a.Date)
	if err != nil {
		return "", fmt.Errorf("bad date %q", a.Date)
	}
	if !a.Opening.Sane() {
		return "", fmt.Errorf("opening balance of %s", a.Opening)
	}
	var b strings.Builder
	page := 1
	head := func() {
		fmt.Fprintf(&b, "%-24s%-24sPage %d\n", "HARBOUR SUPPLIES", day.Format("2 January 2006"), page)
		fmt.Fprintf(&b, "%s  %s\n\n", a.Account, a.Customer)
		fmt.Fprintf(&b, "%-11s%-24s%12s%12s%13s\n", "DATE", "", "YOU OWE", "YOU PAID", "BALANCE")
	}
	balance := a.Opening
	head()
	wide(&b, "OPENING BALANCE", balance)
	sort.SliceStable(a.Entries, func(i, j int) bool { return a.Entries[i].Date < a.Entries[j].Date })
	for i, e := range a.Entries {
		if !e.Amount.Sane() {
			return "", fmt.Errorf("%s: amount of %s", e.Text, e.Amount)
		}
		if i > 0 && i%perPage == 0 {
			wide(&b, "CARRIED FORWARD", balance)
			b.WriteString("\f")
			page++
			head()
			wide(&b, "BROUGHT FORWARD", balance)
		}
		balance += e.Amount
		owe, paid := e.Amount.String(), ""
		if e.Amount < 0 {
			owe, paid = "", (-e.Amount).String()
		}
		fmt.Fprintf(&b, "%-11s%-24.24s%12s%12s%13s\n", e.Date, e.Text, owe, paid, balance)
	}
	charged, err := overdue(&b, a.Overdue, day)
	if err != nil {
		return "", err
	}
	balance += charged
	b.WriteString("\n")
	if balance < 0 && !balance.Zero() {
		wide(&b, "IN YOUR FAVOUR", -balance)
	} else {
		wide(&b, "PLEASE PAY", balance)
	}
	return b.String(), nil
}

// wide is a line with one amount, below the balance.
func wide(b *strings.Builder, label string, a money.Amount) {
	fmt.Fprintf(b, "%-11s%-48s%13s\n", "", label, a)
}

// overdue prints the interest on late invoices, and how old the debts are.
func overdue(b *strings.Builder, late []Overdue, day time.Time) (money.Amount, error) {
	var charged money.Amount
	debts := make([]money.Amount, len(ages))
	for _, o := range late {
		due, err := time.Parse("2006-01-02", o.Due)
		if err != nil {
			return 0, fmt.Errorf("%s: bad date %q", o.Number, o.Due)
		}
		if !o.Amount.Sane() {
			return 0, fmt.Errorf("%s: amount of %s", o.Number, o.Amount)
		}
		days := interest.Days(due, day)
		if days == 0 {
			continue
		}
		extra := interest.For(o.Amount, due, day)
		charged += extra
		wide(b, fmt.Sprintf("INTEREST ON %s, %s, %d DAYS", o.Number, o.Amount, days), extra)
		for i, age := range ages {
			if days <= age.days {
				debts[i] += o.Amount
				break
			}
		}
	}
	if len(late) == 0 {
		return charged, nil
	}
	b.WriteString("\nDAYS LATE   ")
	for _, age := range ages {
		fmt.Fprintf(b, "%15s", age.label)
	}
	b.WriteString("\n            ")
	for _, sum := range debts {
		fmt.Fprintf(b, "%15s", sum)
	}
	b.WriteString("\n")
	return charged, nil
}
