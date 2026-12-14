package diag

type Severity int

const (
	SevError Severity = iota + 1
	SevWarning
	SevInfo
	SevHint
)

type Diag struct {
	Row, Start, End int
	Severity        Severity
	Message         string
}

func (s Severity) IsProblem() bool { return s == SevError || s == SevWarning }

func Problems() [2]Severity { return [2]Severity{SevError, SevWarning} }

type ProblemCount struct {
	Errors, Warnings int
}

func (p ProblemCount) Of(s Severity) int {
	switch s {
	case SevError:
		return p.Errors
	case SevWarning:
		return p.Warnings
	}

	return 0
}

func (p ProblemCount) Worst() Severity {
	for _, s := range Problems() {
		if p.Of(s) > 0 {
			return s
		}
	}

	return 0
}

func (p *ProblemCount) Add(s Severity) {
	switch s {
	case SevError:
		p.Errors++
	case SevWarning:
		p.Warnings++
	}
}
