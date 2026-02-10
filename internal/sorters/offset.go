package sorters

import (
	"sort"

	"go-sort/internal/config"
	"go-sort/internal/fileio"
)

// SortIndexed выполняет сортировку списка индексов (метаданных строк).
func SortIndexed(records []fileio.LineIDX, cfg *config.Config) []fileio.LineIDX {
	// Сортируем слайс индексов, используя ключи
	sort.Slice(records, func(i, j int) bool {
		cmp := compare(records[i].Key, records[j].Key, cfg)

		if cfg.Reverse {
			cmp = -cmp
		}

		// При равных ключах сохраняем оригинальный порядок строк
		if cmp == 0 {
			return records[i].Index < records[j].Index
		}

		return cmp < 0
	})

	// Если нужен флаг Unique, удаляем повторяющиеся ключи на месте
	if cfg.Unique {
		n := 0
		for i := 0; i < len(records); i++ {
			// Пропускаем, если текущий ключ совпадает с предыдущим
			if i > 0 && compare(records[i].Key, records[i-1].Key, cfg) == 0 {
				continue
			}
			records[n] = records[i]
			n++
		}
		// Обрезаем слайс до количества уникальных элементов
		records = records[:n]
	}
	return records
}
