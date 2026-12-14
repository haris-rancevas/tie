package snippet

import (
	"strings"
	"unicode"
)

type Stop struct{ Start, End int }

const finalStop = 0

type parser struct {
	in      []rune
	i       int
	out     []rune
	stops   map[int]Stop
	mirrors map[int][]Stop
}

func Parse(s string) (string, []Stop, [][]Stop) {
	p := &parser{in: []rune(s), stops: map[int]Stop{}, mirrors: map[int][]Stop{}}
	p.body(false)

	if _, final := p.stops[finalStop]; len(p.stops) > 0 && !final {
		p.mark(finalStop, len(p.out), len(p.out))
	}

	indexes := p.order()
	stops, mirrors := make([]Stop, len(indexes)), make([][]Stop, len(indexes))

	for i, index := range indexes {
		stops[i], mirrors[i] = p.stops[index], p.mirrors[index]
	}

	if len(stops) == 0 {
		stops, mirrors = nil, nil
	}

	return string(p.out), stops, mirrors
}

func (p *parser) at(r rune) bool { return p.i < len(p.in) && p.in[p.i] == r }

func (p *parser) body(nested bool) {
	for p.i < len(p.in) {
		r := p.in[p.i]

		switch {
		case r == '\\' && p.i+1 < len(p.in) && strings.ContainsRune(`$}\,|`, p.in[p.i+1]):
			p.out = append(p.out, p.in[p.i+1])
			p.i += 2
		case r == '}' && nested:
			return
		case r == '$':
			p.i++
			p.dollar()
		default:
			p.out = append(p.out, r)
			p.i++
		}
	}
}

func (p *parser) dollar() {
	switch {
	case p.i < len(p.in) && unicode.IsDigit(p.in[p.i]):
		at, index := len(p.out), p.number()

		if first, seen := p.stops[index]; seen {
			p.out = append(p.out, p.out[first.Start:first.End]...)
		}

		p.mark(index, at, len(p.out))
	case p.at('{'):
		p.i++
		p.braced()
	case p.i < len(p.in) && isName(p.in[p.i]):
		p.name()
	default:
		p.out = append(p.out, '$')
	}
}

func (p *parser) braced() {
	start := len(p.out)
	index, numbered := -1, p.i < len(p.in) && unicode.IsDigit(p.in[p.i])

	if numbered {
		index = p.number()
	} else {
		p.name()
	}

	switch {
	case p.at(':'):
		p.i++
		p.body(true)
	case p.at('|') && numbered:
		p.i++
		p.choice()
	}

	if p.at('}') {
		p.i++
	}

	if numbered {
		p.mark(index, start, len(p.out))
	}
}
