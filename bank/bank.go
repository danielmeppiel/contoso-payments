// Package bank reads the file of payments that the bank sends every night.
//
//	HDR HARBOUR   110531
//	110503 C 00000009431 INV 1041 MILLER
//	110504 D 00000000500 CHARGES
//	TRL 00002 C 00000008931
//
// C is money for us, D is money from us. Amounts are in pence, with leading zeros.
// The last line has the number of payments and what they come to.
package bank

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"harbour/money"
)

// Payment is one line of the file.
type Payment struct {
	Day    time.Time
	Amount money.Amount // negative if it left our account
	Text   string
}

// signed reads "C 00000009431".
func signed(s string) (money.Amount, error) {
	if len(s) != 13 || s[1] != ' ' || (s[0] != 'C' && s[0] != 'D') {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	pence, err := strconv.ParseUint(s[2:], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("bad amount %q", s)
	}
	a := money.Amount(pence) / 100
	if s[0] == 'D' {
		a = -a
	}
	return a, nil
}

// Read reads the lines of a file and checks them against its last line.
func Read(lines []string) ([]Payment, error) {
	if len(lines) == 0 || !strings.HasPrefix(lines[0], "HDR ") {
		return nil, fmt.Errorf("the bank's file has no first line")
	}
	var payments []Payment
	var sum money.Amount
	for i, text := range lines[1:] {
		if strings.HasPrefix(text, "TRL ") {
			return payments, trailer(text, len(payments), sum)
		}
		if len(text) < 20 {
			return nil, fmt.Errorf("bank, line %d: too short", i+2)
		}
		day, err := time.Parse("060102", text[:6])
		if err != nil {
			return nil, fmt.Errorf("bank, line %d: bad date %q", i+2, text[:6])
		}
		a, err := signed(text[7:20])
		if err != nil {
			return nil, fmt.Errorf("bank, line %d: %v", i+2, err)
		}
		payments = append(payments, Payment{Day: day, Amount: a, Text: strings.TrimSpace(text[20:])})
		sum += a
	}
	return nil, fmt.Errorf("the bank's file has no last line")
}

func trailer(text string, count int, sum money.Amount) error {
	if len(text) != 23 {
		return fmt.Errorf("bad last line %q", text)
	}
	n, err := strconv.Atoi(text[4:9])
	if err != nil || n != count {
		return fmt.Errorf("%d payments, but the bank says %s", count, text[4:9])
	}
	want, err := signed(text[10:])
	if err != nil {
		return err
	}
	if math.Abs(float64(sum-want)) >= 0.005 {
		return fmt.Errorf("payments of %s, but the bank says %s", sum, want)
	}
	return nil
}
