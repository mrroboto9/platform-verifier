package main

import "testing"

func TestJudge(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantValid  bool
		wantValue  int64
	}{
		{name: "plain positive", input: "42", wantValid: true, wantValue: 42},
		{name: "zero accepted", input: "0", wantValid: true, wantValue: 0},
		{name: "large int64", input: "9223372036854775807", wantValid: true, wantValue: 9223372036854775807},
		{name: "not numeric", input: "abc", wantValid: false},
		{name: "float rejected", input: "3.14", wantValid: false},
		{name: "empty string", input: "", wantValid: false},
		{name: "negative rejected", input: "-7", wantValid: false},
		{name: "overflow rejected", input: "99999999999999999999", wantValid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := judge(tt.input)
			if got.Valid != tt.wantValid {
				t.Errorf("judge(%q).Valid = %v, want %v", tt.input, got.Valid, tt.wantValid)
			}
			if tt.wantValid && got.Value != tt.wantValue {
				t.Errorf("judge(%q).Value = %d, want %d", tt.input, got.Value, tt.wantValue)
			}
		})
	}
}
