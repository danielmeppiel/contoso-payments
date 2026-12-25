// The oracle: an exact model of the six commands, and a fuzzer that compares binaries
// with it.
//
//	go run . [-cmd bill] [-show 3] [-accept] [-legacy] DIR [N] [SEED]
//
// DIR has the binaries bill, account, plan, period, receipts and stock. N random cases
// run per command (3000), after the hand-made ones. The exit code is 1 if anything differs.
//
// -accept compares only whether an input is refused; the original must pass this.
// -legacy models the original instead of the rules, to validate the model itself.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

type testCase struct {
	cmd  string
	args []string
	in   string
	name string
}

var models = map[string]func([]string, string) (string, error){
	"bill": modelBill, "account": modelAccount, "plan": modelPlan,
	"period": modelPeriod, "receipts": modelReceipts, "stock": modelStock,
}

const refused = "refused"

func expect(c testCase) (out string) {
	defer func() {
		if p := recover(); p != nil {
			out = fmt.Sprintf("ORACLE FAILED: %v", p)
		}
	}()
	text, err := models[c.cmd](c.args, c.in)
	if err != nil {
		return refused
	}
	return text
}

func run(dir string, c testCase) string {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(dir, c.cmd), c.args...)
	cmd.Stdin = strings.NewReader(c.in)
	var out bytes.Buffer
	cmd.Stdout = &out
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return "TOOK TOO LONG"
	case err == nil:
		return out.String()
	case !errors.As(err, &exit):
		return "CAN'T RUN: " + err.Error()
	case exit.ExitCode() != 1 || out.Len() > 0:
		// A panic ends with code 2: that is a crash and no refusal.
		return fmt.Sprintf("EXIT CODE %d AND OUTPUT %q", exit.ExitCode(), out.String())
	}
	return refused
}

var amounts = regexp.MustCompile(`-?\d[\d,]*([.,]\d\d)?`)

// kind says how two outputs differ.
func kind(want, got string) string {
	switch {
	case want == got:
		return "same"
	case want == refused:
		return "ACCEPTED, but must be refused"
	case got == refused:
		return "REFUSED, but must be accepted"
	}
	squash := func(s string) string {
		return strings.Join(strings.Fields(amounts.ReplaceAllString(s, "#")), " ")
	}
	if squash(want) != squash(got) {
		return "other text or lines"
	}
	a, b := amounts.FindAllString(want, -1), amounts.FindAllString(got, -1)
	worst := new(big.Rat)
	for i := range a {
		x, y := plainNumber(a[i]), plainNumber(b[i])
		if x == nil || y == nil {
			return "other text or lines"
		}
		if d := new(big.Rat).Abs(new(big.Rat).Sub(x, y)); d.Cmp(worst) > 0 {
			worst = d
		}
	}
	switch {
	case worst.Sign() == 0:
		return "same amounts, other form"
	case worst.Cmp(cent) <= 0:
		return "amounts, by 0.01"
	case worst.Cmp(q("0.05")) <= 0:
		return "amounts, by up to 0.05"
	}
	return "amounts, by more than 0.05"
}

func plainNumber(s string) *big.Rat {
	if n := len(s); n > 3 && s[n-3] == ',' {
		s = s[:n-3] + "." + s[n-2:]
	}
	r, ok := new(big.Rat).SetString(strings.ReplaceAll(s, ",", ""))
	if !ok {
		return nil
	}
	return r
}

func report(c testCase, what, want, got string) {
	fmt.Printf("---- %s %s (%s): %s\n", c.cmd, strings.Join(c.args, " "), c.name, what)
	fmt.Printf("INPUT %s\n", clip(c.in))
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i, shown := 0, 0; i < max(len(w), len(g)) && shown < 8; i++ {
		a, b := "(nothing)", "(nothing)"
		if i < len(w) {
			a = strconv.Quote(w[i])
		}
		if i < len(g) {
			b = strconv.Quote(g[i])
		}
		if a != b {
			fmt.Printf("  line %d\n    want %s\n    got  %s\n", i+1, clip(a), clip(b))
			shown++
		}
	}
}

func clip(s string) string {
	if len(s) > 4000 {
		return s[:4000] + fmt.Sprintf("... (%d bytes)", len(s))
	}
	return s
}

func main() {
	only := flag.String("cmd", "", "only this command")
	show := flag.Int("show", 3, "how many differences of each kind to print")
	accept := flag.Bool("accept", false, "compare only whether inputs are refused")
	flag.BoolVar(&legacy, "legacy", false, "model the original")
	flag.Parse()
	if flag.NArg() < 1 || flag.NArg() > 3 {
		fmt.Fprintln(os.Stderr, "usage: go run . [flags] DIR [N] [SEED]")
		flag.PrintDefaults()
		os.Exit(2)
	}
	n, seed := 3000, int64(1)
	for i, p := range []*int64{nil, &seed} {
		if flag.NArg() > i+1 {
			v, err := strconv.ParseInt(flag.Arg(i+1), 10, 64)
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
			if p == nil {
				n = int(v)
			} else {
				*p = v
			}
		}
	}

	failed := false
	for _, name := range []string{"bill", "account", "plan", "period", "receipts", "stock"} {
		if *only != "" && *only != name {
			continue
		}
		cases := handMade(name)
		hand := len(cases)
		for i := 0; i < n; i++ {
			c := generate(name, rand.New(rand.NewSource(seed*1000003+int64(i))))
			c.name = fmt.Sprintf("random %d, seed %d", i, seed)
			cases = append(cases, c)
		}
		want, got := make([]string, len(cases)), make([]string, len(cases))
		jobs := make(chan int)
		var wait sync.WaitGroup
		for w := 0; w < runtime.NumCPU()*2; w++ {
			wait.Add(1)
			go func() {
				defer wait.Done()
				for i := range jobs {
					want[i], got[i] = expect(cases[i]), run(flag.Arg(0), cases[i])
				}
			}()
		}
		for i := range cases {
			jobs <- i
		}
		close(jobs)
		wait.Wait()

		count, noes := map[string]int{}, 0
		var kinds []string
		for i, c := range cases {
			if want[i] == refused {
				noes++
			}
			k := kind(want[i], got[i])
			if *accept && (want[i] == refused) == (got[i] == refused) && !strings.HasPrefix(want[i], "ORACLE FAILED") {
				k = "same"
			}
			if count[k] == 0 {
				kinds = append(kinds, k)
			}
			count[k]++
			if k != "same" && count[k] <= *show {
				report(c, k, want[i], got[i])
			}
		}
		fmt.Printf("==== %-8s %d hand-made and %d random cases, %d of them to be refused\n", name, hand, n, noes)
		for _, k := range kinds {
			fmt.Printf("     %6d  %s\n", count[k], k)
			failed = failed || k != "same"
		}
	}
	if failed {
		os.Exit(1)
	}
}
