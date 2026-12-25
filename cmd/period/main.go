// Command period reads ledger lines and prints a report about a month, a quarter or a year:
//
//	period commission 2011-05 < ledger.csv
//	period tax 2011-2 < ledger.csv
//	period year 2011 < ledger.csv
package main

import (
	"fmt"
	"os"
	"strconv"

	"harbour/commission"
	"harbour/ledger"
	"harbour/taxreturn"
	"harbour/yearend"
)

func main() {
	if len(os.Args) != 3 {
		fail(fmt.Errorf("usage: period commission|tax|year WHICH < ledger.csv"))
	}
	report, which := os.Args[1], os.Args[2]
	rows, err := ledger.Read(os.Stdin)
	if err != nil {
		fail(err)
	}
	switch report {
	case "commission":
		fmt.Print(commission.Print(rows, which))
	case "tax":
		fmt.Print(taxreturn.Print(taxreturn.Make(rows, which), which))
	case "year":
		year, err := strconv.Atoi(which)
		if err != nil {
			fail(fmt.Errorf("bad year %q", which))
		}
		fmt.Print(yearend.Print(rows, year))
	default:
		fail(fmt.Errorf("no report called %q", report))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "period:", err)
	os.Exit(1)
}
