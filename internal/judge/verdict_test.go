package judge

import "testing"

func TestVerdictCodes(t *testing.T) {
	tests := []struct {
		verdict Verdict
		code    string
	}{
		{Accepted, "AC"},
		{WrongAnswer, "WA"},
		{TimeLimitExceeded, "TLE"},
		{MemoryLimitExceeded, "MLE"},
		{OutputLimitExceeded, "OLE"},
		{RuntimeError, "RE"},
		{CompilationError, "CE"},
		{InternalError, "IE"},
	}

	for _, tt := range tests {
		if string(tt.verdict) != tt.code {
			t.Errorf("got verdict %q, want %q", tt.verdict, tt.code)
		}
		if !tt.verdict.Valid() {
			t.Errorf("Valid() rejected %q", tt.verdict)
		}
	}
}

func TestInvalidVerdicts(t *testing.T) {
	for _, v := range []Verdict{"", "ac", "OK", "unknown"} {
		if v.Valid() {
			t.Errorf("Valid() accepted %q", v)
		}
	}
}
