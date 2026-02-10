package sorters

import (
	"sort"

	"go-sort/internal/config"
	"go-sort/internal/strutil"
)

// Record представляет строку и её исходный индекс для сохранения стабильности сортировки.
type Record struct {
	Key   string
	Index int
}

// sortByColumn сортирует строки по указанной колонке.
func sortByColumn(lines []string, cfg *config.Config) ([]string, error) {
	records := make([]Record, len(lines))

	// Извлекаем ключи из указанной колонки для каждой строки
	for i, line := range lines {
		key := strutil.ExtractColumn(line, cfg.Delimiter, cfg.Column)
		records[i] = Record{Key: key, Index: i}
	}

	// Сортируем записи по ключам
	sort.Slice(records, func(i, j int) bool {
		a := records[i].Key
		b := records[j].Key

		cmp := compare(a, b, cfg)

		if cfg.Reverse {
			cmp = -cmp
		}

		// Сохраняем стабильность сортировки при равных ключах сравнивая индексы
		if cmp == 0 {
			return records[i].Index < records[j].Index
		}

		return cmp < 0
	})

	// Собираем отсортированные строки обратно
	result := make([]string, len(lines))
	for i, rec := range records {
		result[i] = lines[rec.Index]
	}

	// Удаляем дубликаты, если установлен флаг Unique
	if cfg.Unique {
		result = uniqueSortedLines(result)
	}

	return result, nil
}
