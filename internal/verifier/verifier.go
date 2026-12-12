// Package verifier implements the deterministic judge at the heart of
// the platform: proposals come in, structured verdicts come out.
// Failures are return values, never panics.
package verifier

import "strconv"

// Verdict is the structured result of judging a proposal.
type Verdict struct {
	Input  string `json:"input"`
	Valid  bool   `json:"valid"`
	Value  int64  `json:"value,omitempty"`
	Reason string `json:"reason"`
}

// Judge evaluates a single proposed value and returns a verdict.
// It never fails: unparseable or unacceptable input is reported
// in the verdict, not as an error.
func Judge(input string) Verdict {
	n, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		return Verdict{Input: input, Valid: false, Reason: "not a valid integer"}
	}
	if n < 0 {
		return Verdict{Input: input, Valid: false, Value: n, Reason: "negative values rejected"}
	}
	return Verdict{Input: input, Valid: true, Value: n, Reason: "within acceptable bounds"}
}
