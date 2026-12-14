package bar

func Count(items []string) int {
	return len(items)
}

func Longest(items []string) string {
	longest := ""

	for _, item := range items {
		if len(item) > len(longest) {
			longest = item
		}
	}

	return longest
}
