package sorters

import (
	"sort"

	"go-sort/internal/config"
)

// Sort - это основная функция, выполняющая сортировку всех строк
func Sort(lines []string, cfg *config.Config) ([]string, error) {
	// Если указана колонка, поручаем сортировку специальной функции
	if cfg.Column > 0 {
		return sortByColumn(lines, cfg)
	}

	// Создаем копию, чтобы не менять оригинальный слайс
	sorted := make([]string, len(lines))
	copy(sorted, lines)

	// Выполняем сортировку слайса
	sort.Slice(sorted, func(i, j int) bool {
		cmp := compare(sorted[i], sorted[j], cfg)

		if cfg.Reverse {
			cmp = -cmp
		}

		// При равенстве сохраняем стабильный порядок
		if cmp == 0 {
			return i < j
		}

		return cmp < 0
	})

	// Применяем фильтр уникальности, если нужно
	if cfg.Unique {
		sorted = uniqueSortedLines(sorted)
	}

	return sorted, nil
}
