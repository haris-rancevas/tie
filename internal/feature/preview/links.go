package preview

import (
	"tie/internal/feature/preview/internal/markdown"
)

func hotspotAt(spots []markdown.Hotspot, row, col int) (markdown.Hotspot, bool) {
	for _, s := range spots {
		if s.Row == row && col >= s.From && col < s.To {
			return s, true
		}
	}

	return markdown.Hotspot{}, false
}
