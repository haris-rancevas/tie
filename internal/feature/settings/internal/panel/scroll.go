package panel

func (p *Model) scrollToSelection() {
	if p.followSelection && p.hasSelection() {
		p.top = min(max(p.top, p.lastLineOf(p.selected)-p.height+1), p.lineOf(p.selected))
	}

	p.followSelection = false
	p.top = max(0, min(p.top, len(p.lines)-p.height))
}

func (p *Model) hiddenBeyond(step int) bool {
	if step < 0 {
		return p.top > 0
	}

	return p.top+p.height < len(p.lines)
}

func (p *Model) lineOf(row int) int {
	for i, l := range p.lines {
		if l.row == row {
			return i
		}
	}

	return 0
}

func (p *Model) lastLineOf(row int) int {
	last := 0

	for i, l := range p.lines {
		if l.row == row {
			last = i
		}
	}

	return last
}

func (p *Model) selectedLineIndex() int { return p.lineOf(p.selected) - p.top }
