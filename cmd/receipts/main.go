// Command receipts matches payments with open invoices. It reads both from standard
// input, the open invoices first: cat open.csv bank.txt | receipts
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"harbour/bank"
	"harbour/receipts"
)

func main() {
	text, err := io.ReadAll(os.Stdin)
	if err != nil {
		fail(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n")
	start := 0
	for start < len(lines) && !strings.HasPrefix(lines[start], "HDR ") {
		start++
	}
	book, err := receipts.ReadOpen(lines[:start])
	if err != nil {
		fail(err)
	}
	payments, err := bank.Read(lines[start:])
	if err != nil {
		fail(err)
	}
	for _, p := range payments {
		book.Take(p)
	}
	fmt.Print(book.Print())
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "receipts:", err)
	os.Exit(1)
}
