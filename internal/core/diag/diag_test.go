package diag

import "testing"

func TestCountProblemsKeepsErrorsAndWarningsApart(t *testing.T) {
	cases := []struct {
		in    []Severity
		want  ProblemCount
		worst Severity
	}{
		{[]Severity{SevWarning, SevError, SevHint, SevError}, ProblemCount{Errors: 2, Warnings: 1}, SevError},
		{[]Severity{SevWarning, SevInfo}, ProblemCount{Warnings: 1}, SevWarning},
		{[]Severity{SevHint, SevInfo}, ProblemCount{}, 0},
	}

	for _, c := range cases {
		var got ProblemCount
		for _, severity := range c.in {
			got.Add(severity)
		}

		if got != c.want {
			t.Errorf("%v: %+v, want %+v", c.in, got, c.want)
		}

		if worst := got.Worst(); worst != c.worst {
			t.Errorf("%v: worst %v, want %v", c.in, worst, c.worst)
		}
	}
}
