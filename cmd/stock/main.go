// Command stock reads deliveries and counts, and prints what the goods are worth on a
// day: stock 2011-12-31 < stock.csv
package main

import (
	"fmt"
	"os"
	"time"

	"harbour/stock"
)

func main() {
	if len(os.Args) != 2 {
		fail(fmt.Errorf("usage: stock DATE < stock.csv"))
	}
	day, err := time.Parse("2006-01-02", os.Args[1])
	if err != nil {
		fail(fmt.Errorf("bad date %q", os.Args[1]))
	}
	items, err := stock.Read(os.Stdin)
	if err != nil {
		fail(err)
	}
	fmt.Print(stock.Print(items, day))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "stock:", err)
	os.Exit(1)
}
