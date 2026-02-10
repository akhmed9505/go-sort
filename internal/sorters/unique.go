package sorters

// uniqueSortedLines удаляет дубликаты из списка строк
func uniqueSortedLines(lines []string) []string {
	if len(lines) == 0 {
		return lines
	}

	seen := make(map[string]bool)
	result := make([]string, 0, len(lines))

	for _, line := range lines {
		if !seen[line] {
			seen[line] = true
			result = append(result, line)
		}
	}

	return result
}
