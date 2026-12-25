// Package commission works out what the sales agents earn.
package commission

import (
	"fmt"
	"sort"
	"strings"

	"harbour/exact"
	"harbour/ledger"
	"harbour/money"
)

// steps: percent on the part of the month's sales up to a limit. The last has none.
var steps = []struct {
	upTo    money.Amount
	percent int64
}{
	{5000 * money.Pound, 3},
	{20000 * money.Pound, 4},
	{0, 5},
}

// On is the commission on an agent's net sales of a month. If more came back than
// was sold, the agent pays back at the lowest step. All steps are rounded together.
func On(sales money.Amount) money.Amount {
	var sum exact.Number
	var below money.Amount
	for _, s := range steps {
		if s.upTo == 0 || sales <= s.upTo {
			sum = sum.Plus((sales - below).Exact().Percent(exact.Of(s.percent)))
			break
		}
		sum = sum.Plus((s.upTo - below).Exact().Percent(exact.Of(s.percent)))
		below = s.upTo
	}
	return money.Round(sum)
}

// Print lists the agents for a month like 2011-05. Sales without an agent are the house's.
func Print(rows []ledger.Row, month string) string {
	sales := map[string]money.Amount{}
	for _, r := range rows {
		if r.Agent == "" || r.Day.Format("2006-01") != month {
			continue
		}
		if k := r.Kind(); k == "I" || k == "C" {
			sales[r.Agent] += r.Net
		}
	}
	var agents []string
	for agent := range sales {
		agents = append(agents, agent)
	}
	sort.Strings(agents)
	var b strings.Builder
	fmt.Fprintf(&b, "COMMISSION %s\n\n%-20s%14s%14s\n", month, "AGENT", "SALES", "COMMISSION")
	var all, earned money.Amount
	for _, agent := range agents {
		c := On(sales[agent])
		fmt.Fprintf(&b, "%-20.20s%14s%14s\n", agent, sales[agent], c)
		all += sales[agent]
		earned += c
	}
	fmt.Fprintf(&b, "%-20s%14s%14s\n", "TOTAL", all, earned)
	return b.String()
}
