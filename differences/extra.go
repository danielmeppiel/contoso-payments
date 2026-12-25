package main

import (
	"bufio"
	"encoding/json"
	"os"
)

type plainCase struct {
	Cmd  string   `json:"cmd"`
	Args []string `json:"args"`
	In   string   `json:"in"`
	Name string   `json:"name"`
	Want string   `json:"want"`
	Got  string   `json:"got"`
}

var dumped *json.Encoder

// dump keeps every difference in full, beside the helper's own report.
func dump(c testCase, want, got string) {
	if dumped == nil {
		f, err := os.Create(os.Getenv("DUMP"))
		if err != nil {
			panic(err)
		}
		dumped = json.NewEncoder(f)
	}
	dumped.Encode(plainCase{c.cmd, c.args, c.in, c.name, want, got})
}

// With CASES, only answer the cases of that file, one JSON object per line.
func init() {
	path := os.Getenv("CASES")
	if path == "" {
		return
	}
	in, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	out := bufio.NewWriter(os.Stdout)
	answer := json.NewEncoder(out)
	for read := json.NewDecoder(in); read.More(); {
		var c plainCase
		if err := read.Decode(&c); err != nil {
			panic(err)
		}
		text, _, _ := expect(testCase{cmd: c.Cmd, args: c.Args, in: c.In})
		answer.Encode(text)
	}
	out.Flush()
	os.Exit(0)
}
