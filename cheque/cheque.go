// Package cheque writes amounts in words, as the bank wants them on a cheque.
package cheque

import (
	"fmt"
	"strings"

	"harbour/money"
)

var ones = strings.Fields(`zero one two three four five six seven eight nine ten eleven twelve
	thirteen fourteen fifteen sixteen seventeen eighteen nineteen`)

var tens = strings.Fields("- - twenty thirty forty fifty sixty seventy eighty ninety")

func below1000(n int) string {
	var words []string
	if n >= 100 {
		words = append(words, ones[n/100], "hundred")
		n %= 100
		if n == 0 {
			return strings.Join(words, " ")
		}
		words = append(words, "and")
	}
	switch {
	case n < 20:
		words = append(words, ones[n])
	case n%10 == 0:
		words = append(words, tens[n/10])
	default:
		words = append(words, tens[n/10]+"-"+ones[n%10])
	}
	return strings.Join(words, " ")
}

// Words writes a positive amount in words. From a million on, the bank wants a transfer.
func Words(a money.Amount) string {
	pence := int(float64(a)*100 + 0.5)
	pounds := pence / 100
	pence %= 100
	if pounds >= 1000000 {
		return "BY BANK TRANSFER"
	}
	text := below1000(pounds % 1000)
	if pounds >= 1000 {
		thousands := below1000(pounds/1000) + " thousand"
		switch rest := pounds % 1000; {
		case rest == 0:
			text = thousands
		case rest < 100:
			text = thousands + " and " + text
		default:
			text = thousands + " " + text
		}
	}
	unit := "pounds"
	if pounds == 1 {
		unit = "pound"
	}
	return fmt.Sprintf("%s %s and %02d pence", text, unit, pence)
}
