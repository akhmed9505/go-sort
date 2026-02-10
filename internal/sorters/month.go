package sorters

import "strings"

// Словарь для перевода названия месяца в его порядковый номер
var monthMap = map[string]int{
	"jan": 1, "feb": 2, "mar": 3, "apr": 4, "may": 5, "jun": 6,
	"jul": 7, "aug": 8, "sep": 9, "oct": 10, "nov": 11, "dec": 12,
}

// compareMonth сравнивает строки как названия месяцев.
func compareMonth(a, b string) int {
	// Приводим к нижнему регистру и убираем пробелы для поиска в словаре
	ma := monthMap[strings.ToLower(strings.TrimSpace(a))]
	mb := monthMap[strings.ToLower(strings.TrimSpace(b))]

	// Если названия не найдены в словаре, мапа вернет 0
	if ma == 0 && mb == 0 {
		return 0
	}
	if ma == 0 {
		return -1
	}
	if mb == 0 {
		return 1
	}

	// Сравниваем порядковые номера месяцев
	if ma < mb {
		return -1
	}
	if ma > mb {
		return 1
	}
	return 0
}
