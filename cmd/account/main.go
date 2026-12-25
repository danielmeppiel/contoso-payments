// Command account reads one customer's account as JSON and prints the monthly statement.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"harbour/statement"
)

func main() {
	var account statement.Account
	err := json.NewDecoder(os.Stdin).Decode(&account)
	if err == nil {
		var text string
		if text, err = statement.Monthly(account); err == nil {
			fmt.Print(text)
			return
		}
	}
	fmt.Fprintln(os.Stderr, "account:", err)
	os.Exit(1)
}
