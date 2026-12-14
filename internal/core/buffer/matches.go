package buffer

import "tie/internal/core/buffer/internal/matching"

func (b *Buffer) CountMatches(q string) int {
	if b.counted.query == q && b.counted.version == b.Version {
		return b.counted.n
	}

	query := matching.New(q)
	n := 0

	for _, line := range b.Lines {
		for range query.Columns(line, 0, len(line), false) {
			n++
		}
	}

	b.counted = matchCount{b.Version, q, n}

	return n
}

func (b *Buffer) MatchPosition(q string, at Pos) (current, total int) {
	total = b.CountMatches(q)
	wanted := matchPlace{b.Version, 0, q, at}

	if b.placed.version == wanted.version && b.placed.query == q && b.placed.at == at {
		return b.placed.current, total
	}

	wanted.current = b.matchNumberAt(q, at)
	b.placed = wanted

	return wanted.current, total
}

func (b *Buffer) matchNumberAt(q string, at Pos) int {
	query := matching.New(q)
	before := 0

	for row := range at.Row {
		line := b.Lines[row]
		for range query.Columns(line, 0, len(line), false) {
			before++
		}
	}

	for col := range query.Columns(b.Lines[at.Row], 0, at.Col+1, false) {
		if col == at.Col {
			return before + 1
		}

		before++
	}

	return 0
}
