package snippet

import (
	"maps"
	"slices"
	"strings"
	"unicode"
)

func (p *parser) choice() {
	options := strings.Split(p.until('|'), ",")
	p.out = append(p.out, []rune(options[0])...)
	p.i++
}

func (p *parser) until(end rune) string {
	from := p.i

	for p.i < len(p.in) && p.in[p.i] != end {
		p.i++
	}

	return string(p.in[from:p.i])
}

func (p *parser) number() int {
	n := 0

	for p.i < len(p.in) && unicode.IsDigit(p.in[p.i]) {
		n = n*10 + int(p.in[p.i]-'0')
		p.i++
	}

	return n
}

func (p *parser) name() {
	for p.i < len(p.in) && isName(p.in[p.i]) {
		p.i++
	}
}

func isName(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }

func (p *parser) mark(index, start, end int) {
	if _, seen := p.stops[index]; seen {
		p.mirrors[index] = append(p.mirrors[index], Stop{start, end})

		return
	}

	p.stops[index] = Stop{start, end}
}

func (p *parser) order() []int {
	indexes := slices.Sorted(maps.Keys(p.stops))

	if len(indexes) > 0 && indexes[0] == finalStop {
		indexes = append(indexes[1:], finalStop)
	}

	return indexes
}
