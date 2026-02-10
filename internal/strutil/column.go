package strutil

import "strings"

// ExtractColumn извлекает N-ю колонку из строки, используя указанный разделитель.
// Индекс колонки начинается с 1. Если индекс вне диапазона, возвращается пустая строка.
func ExtractColumn(line, delimiter string, colIndex int) string {
	if colIndex <= 0 {
		return ""
	}

	// Ищем N-ю колонку перебором без создания лишних массивов
	start := 0
	for i := 1; i < colIndex; i++ {
		idx := strings.Index(line[start:], delimiter)
		if idx == -1 {
			return ""
		}
		start += idx + len(delimiter)
	}

	// start указывает на начало нужной колонки.
	// Ищем её конец (следующий разделитель).
	end := strings.Index(line[start:], delimiter)
	if end == -1 {
		// Это последняя колонка в строке
		return line[start:]
	}
	return line[start : start+end]
}
