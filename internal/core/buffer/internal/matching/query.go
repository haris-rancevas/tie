package matching

import (
	"iter"
	"strings"
	"unicode"
)

type Query struct{ folded []rune }

func New(text string) Query {
	return Query{folded: []rune(strings.ToLower(text))}
}

func (q Query) Touching(line []rune, from, to int) iter.Seq[int] {
	return q.Columns(line, from-len(q.folded)+1, to, false)
}

func (q Query) Columns(line []rune, from, to int, back bool) iter.Seq[int] {
	return func(yield func(int) bool) {
		if len(q.folded) == 0 {
			return
		}

		first := max(0, from)
		end := min(to, len(line)-len(q.folded)+1)
		for i := first; i < end; i++ {
			col := i
			if back {
				col = end - 1 - (i - first)
			}

			if q.matches(line[col:]) && !yield(col) {
				return
			}
		}
	}
}

func (q Query) matches(line []rune) bool {
	for i, r := range q.folded {
		if unicode.ToLower(line[i]) != r {
			return false
		}
	}

	return true
}
