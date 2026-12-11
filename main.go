package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

// Verdict is the structured result of judging a proposal.
type Verdict struct {
	Input  string `json:"input"`
	Valid  bool   `json:"valid"`
	Value  int64  `json:"value,omitempty"`
	Reason string `json:"reason"`
}

func judge(input string) Verdict {
	n, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		return Verdict{Input: input, Valid: false, Reason: "not a valid integer"}
	}
	if n < 0 {
		return Verdict{Input: input, Valid: false, Value: n, Reason: "negative values rejected"}
	}
	return Verdict{Input: input, Valid: true, Value: n, Reason: "within acceptable bounds"}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: verifier <proposed-value>")
		os.Exit(2)
	}
	v := judge(os.Args[1])
	out, _ := json.Marshal(v)
	fmt.Println(string(out))
	if !v.Valid {
		os.Exit(1)
	}
}
