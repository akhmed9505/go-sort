package sorters

import (
	"fmt"
	"os"

	"go-sort/internal/config"
	"go-sort/internal/strutil"
)

// Check проверяет отсортированы ли строки в соответствии с конфигурацией.
func Check(lines []string, cfg *config.Config) error {
	if len(lines) <= 1 {
		return nil
	}

	for i := 1; i < len(lines); i++ {
		prevLine, currLine := lines[i-1], lines[i]

		prevKey, currKey := prevLine, currLine
		// Если задана колонка, то проверяем только её
		if cfg.Column > 0 {
			prevKey = strutil.ExtractColumn(prevLine, cfg.Delimiter, cfg.Column)
			currKey = strutil.ExtractColumn(currLine, cfg.Delimiter, cfg.Column)
		}

		// Сравниваем соседние элементы
		cmp := compare(prevKey, currKey, cfg)

		if cfg.Reverse {
			cmp = -cmp
		}

		// Если текущий элемент меньше предыдущего (или равен при флаге Unique), порядок нарушен
		if cmp > 0 || (cfg.Unique && cmp == 0) {
			fmt.Fprintf(os.Stderr, "sort: disorder at line %d: %q > %q\n", i+1, prevLine, currLine)
			os.Exit(1)
		}
	}

	return nil
}
