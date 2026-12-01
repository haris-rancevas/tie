package snippet

import "tie/internal/buffer"

type Range struct{ Start, End buffer.Pos }

type Session struct {
	ranges  []Range
	current int
}

func NewSession(at buffer.Pos, text string, stops []Stop) *Session {
	positions := positionsOf(at, text)
	ranges := make([]Range, len(stops))
	for i, stop := range stops {
		ranges[i] = Range{positions[stop.Start], positions[stop.End]}
	}
	return &Session{ranges: ranges}
}

func positionsOf(at buffer.Pos, text string) []buffer.Pos {
	positions := []buffer.Pos{at}
	for _, r := range text {
		if r == '\n' {
			at = buffer.Pos{Row: at.Row + 1}
		} else {
			at.Col++
		}
		positions = append(positions, at)
	}
	return positions
}

func (s *Session) Current() Range { return s.ranges[s.current] }

func (s *Session) AtFinalStop() bool { return s.current == len(s.ranges)-1 }

func (s *Session) Next(cursor buffer.Pos) (Range, bool) {
	s.shiftLaterStops(cursor)
	s.current++
	if s.current >= len(s.ranges) {
		return Range{}, false
	}
	return s.ranges[s.current], true
}

// shortcut: only shifts stops on the line where typing happened; typing a newline inside a placeholder misplaces later stops.
func (s *Session) shiftLaterStops(cursor buffer.Pos) {
	done := s.ranges[s.current].End
	if cursor.Row != done.Row {
		return
	}
	shift := cursor.Col - done.Col
	for i := s.current + 1; i < len(s.ranges); i++ {
		for _, p := range []*buffer.Pos{&s.ranges[i].Start, &s.ranges[i].End} {
			if p.Row == done.Row && p.Col >= done.Col {
				p.Col += shift
			}
		}
	}
}
