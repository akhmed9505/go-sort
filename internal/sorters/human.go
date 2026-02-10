package sorters

import (
	"regexp"
	"strconv"
)

// Шаблон для поиска числа и суффикса размера (K, M, G и т.д.)
var sizeRegex = regexp.MustCompile(`^(\d+(?:\.\d+)?)\s*(K|M|G|T|P|E|KB|MB|GB|TB|PB|EB)?$`)

// parseHumanSize переводит строки типа "10K" или "1.5M" в число байт.
func parseHumanSize(s string) (float64, error) {
	submatch := sizeRegex.FindStringSubmatch(s)
	if submatch == nil {
		return 0, &strconv.NumError{Func: "ParseFloat", Num: s, Err: strconv.ErrSyntax}
	}

	// Парсим числовую часть
	num, err := strconv.ParseFloat(submatch[1], 64)
	if err != nil {
		return 0, err
	}

	// Умножаем число на соответствующий множитель в зависимости от суффикса
	unit := submatch[2]
	switch unit {
	case "K", "KB":
		num *= 1 << 10
	case "M", "MB":
		num *= 1 << 20
	case "G", "GB":
		num *= 1 << 30
	case "T", "TB":
		num *= 1 << 40
	case "P", "PB":
		num *= 1 << 50
	case "E", "EB":
		num *= 1 << 60
	}

	return num, nil
}

// compareHumanSize сравнивает две строки с размерами данных.
func compareHumanSize(a, b string) int {
	va, errA := parseHumanSize(a)
	vb, errB := parseHumanSize(b)

	// Если оба не распарсились, считаем их равными
	if errA != nil && errB != nil {
		return 0
	}
	// Если одна строка не распарсилась, она считается меньшей
	if errA != nil {
		return -1
	}
	if errB != nil {
		return 1
	}

	if va < vb {
		return -1
	}
	if va > vb {
		return 1
	}
	return 0
}
