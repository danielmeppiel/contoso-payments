// Command plan reads who wants to pay how much in how many months, and prints the plan.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"harbour/exact"
	"harbour/instalment"
)

type request struct {
	Customer string       `json:"customer"`
	Amount   exact.Number `json:"amount"`
	Months   int          `json:"months"`
	Start    string       `json:"start"`
}

func plan() (string, error) {
	var r request
	if err := json.NewDecoder(os.Stdin).Decode(&r); err != nil {
		return "", err
	}
	start, err := time.Parse("2006-01-02", r.Start)
	if err != nil {
		return "", fmt.Errorf("bad date %q", r.Start)
	}
	p, err := instalment.MakeExact(r.Amount, r.Months, start)
	if err != nil {
		return "", err
	}
	return instalment.Print(r.Customer, p), nil
}

func main() {
	text, err := plan()
	if err != nil {
		fmt.Fprintln(os.Stderr, "plan:", err)
		os.Exit(1)
	}
	fmt.Print(text)
}
