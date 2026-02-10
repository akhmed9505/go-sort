package sorters

import (
	"strings"
	
	"go-sort/internal/config"
)

// compare - это основная функция сравнения, которая выбирает логику на основе флажков.
func compare(a, b string, cfg *config.Config) int {
	// Игнорируем пробелы в конце, если задан флаг -b
	if cfg.IgnoreTrailWS {
		a = trimTrailingBlanks(a)
		b = trimTrailingBlanks(b)
	}

	// Сравнение по месяцам (-M)
	if cfg.Month {
		return compareMonth(a, b)
	}
	// Сравнение размеров данных (-h)
	if cfg.HumanNumeric {
		return compareHumanSize(a, b)
	}
	// Обычное числовое сравнение (-n)
	if cfg.Numeric {
		return compareNumeric(a, b)
	}

	// Стандартное лексикографическое сравнение (по алфавиту)
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

// trimTrailingBlanks - удаляет пробельные символы в конце строки.
func trimTrailingBlanks(s string) string {
	return strings.TrimRight(s, " \t\r\n")
}
