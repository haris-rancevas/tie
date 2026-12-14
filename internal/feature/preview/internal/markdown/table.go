package markdown

import (
	east "github.com/yuin/goldmark/extension/ast"
)

const cellPadding = 1

type cell struct {
	lines []line
	align east.Alignment
}

func (d *document) table(n *east.Table, width int) []line {
	var contents [][][]atom
	var natural []int

	for row := n.FirstChild(); row != nil; row = row.NextSibling() {
		_, header := row.(*east.TableHeader)
		var cells [][]atom

		for c := row.FirstChild(); c != nil; c = c.NextSibling() {
			atoms := d.inline(c, style{bold: header})

			if len(cells) >= len(natural) {
				natural = append(natural, 0)
			}

			natural[len(cells)] = max(natural[len(cells)], unwrappedWidth(atoms))
			cells = append(cells, atoms)
		}

		contents = append(contents, cells)
	}

	widths := fitColumns(natural, width)
	rows := make([][]cell, len(contents))

	for r, cells := range contents {
		for column, atoms := range cells {
			align := east.AlignLeft

			if column < len(n.Alignments) {
				align = n.Alignments[column]
			}

			rows[r] = append(rows[r], cell{lines: wrap(atoms, widths[column]), align: align})
		}
	}

	return grid(rows, widths, func(row int) bool { return row == 0 })
}

func unwrappedWidth(atoms []atom) int {
	width := 0

	for _, a := range atoms {
		width += a.width()
	}

	return width
}

func fitColumns(natural []int, width int) []int {
	room := width - (len(natural) + 1) - 2*cellPadding*len(natural)
	widths := make([]int, len(natural))
	left, open := room, len(natural)

	for open > 0 {
		share, settled := max(1, left/open), false

		for i, w := range natural {
			if widths[i] == 0 && max(1, w) <= share {
				widths[i], left, open, settled = max(1, w), left-max(1, w), open-1, true
			}
		}

		if !settled {
			for i := range widths {
				if widths[i] == 0 {
					widths[i] = share
				}
			}

			break
		}
	}

	return widths
}
