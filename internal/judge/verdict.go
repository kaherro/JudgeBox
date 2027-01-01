package judge

// Verdict is the final outcome of judging a submission.
// The zero value means no verdict has been assigned.
type Verdict string

const (
	Accepted            Verdict = "AC"
	WrongAnswer         Verdict = "WA"
	TimeLimitExceeded   Verdict = "TLE"
	MemoryLimitExceeded Verdict = "MLE"
	OutputLimitExceeded Verdict = "OLE"
	RuntimeError        Verdict = "RE"
	CompilationError    Verdict = "CE"
	InternalError       Verdict = "IE"
)

func (v Verdict) Valid() bool {
	switch v {
	case Accepted, WrongAnswer, TimeLimitExceeded, MemoryLimitExceeded,
		OutputLimitExceeded, RuntimeError, CompilationError, InternalError:
		return true
	default:
		return false
	}
}
