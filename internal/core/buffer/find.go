package buffer

import (
	"slices"

	"tie/internal/core/buffer/internal/matching"
)

func (b *Buffer) MatchesTouching(row int, q string, from, to int) []int {
	return slices.Collect(matching.New(q).Touching(b.Lines[row], from, to))
}

func (b *Buffer) Find(q string, from Pos, back bool) (Pos, bool) {
	query := matching.New(q)
	n, step := len(b.Lines), 1
	if back {
		step = -1
	}

	for i := 0; i <= n; i++ {
		row := ((from.Row+i*step)%n + n) % n
		line := b.Lines[row]
		start, end := 0, len(line)
		if i == 0 {
			if back {
				end = from.Col
			} else {
				start = from.Col + 1
			}
		}

		for col := range query.Columns(line, start, end, back) {
			return Pos{row, col}, true
		}
	}

	return Pos{}, false
}
