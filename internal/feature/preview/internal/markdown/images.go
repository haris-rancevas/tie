package markdown

import (
	"strings"

	"github.com/yuin/goldmark/ast"
)

func (d *document) imageBlock(n ast.Node, width int) []line {
	var targets []string
	var collect func(ast.Node) bool
	collect = func(parent ast.Node) bool {
		for c := parent.FirstChild(); c != nil; c = c.NextSibling() {
			switch c := c.(type) {
			case *ast.Image:
				targets = append(targets, string(c.Destination))
			case *ast.Link:
				if !collect(c) {
					return false
				}
			case *ast.Text:
				if strings.TrimSpace(string(c.Segment.Value(d.source))) != "" {
					return false
				}
			default:
				return false
			}
		}

		return true
	}

	if !collect(n) || len(targets) == 0 {
		return nil
	}

	var blocks [][]line

	for _, target := range targets {
		picture, ok := d.drawImage(target, width)

		if !ok {
			return nil
		}

		blocks = append(blocks, picture)
	}

	return joinBlocks(blocks...)
}

func (d *document) drawImage(target string, width int) ([]line, bool) {
	if d.opts.Image == nil || target == "" {
		return nil, false
	}

	rows, ok := d.opts.Image(target, width)

	if !ok {
		return nil, false
	}

	*d.images = append(*d.images, target)
	out := make([]line, len(rows))

	for i, row := range rows {
		out[i] = line{text: row}
	}

	return out, true
}
