package sorters

import (
	"strconv"
)

// compareNumeric сравнивает строки как числа с плавающей точкой.
func compareNumeric(a, b string) int {
	// Пытаемся преобразовать строки в числа
	va, errA := strconv.ParseFloat(a, 64)
	vb, errB := strconv.ParseFloat(b, 64)

	// Если оба значения нечисловые, то они считаются равными
	if errA != nil && errB != nil {
		return 0
	}
	// Если попадётся нечисловое значение, то оно будет считаться меньшим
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
