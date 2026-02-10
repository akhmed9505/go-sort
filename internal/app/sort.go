package app

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"go-sort/internal/config"
	"go-sort/internal/fileio"
	"go-sort/internal/sorters"
)

// Run выполняет сортировку по конфигурации.
func Run(cfg *config.Config) error {
	// Если это файл и не проверка (check), то используем оптимизацию по памяти
	if cfg.File != "" && !cfg.Check {
		f, err := os.Open(cfg.File)
		if err != nil {
			return fmt.Errorf("cannot open file: %w", err)
		}
		defer f.Close()

		// Получаем индексы строк
		indices, err := fileio.IndexFile(f, cfg)
		if err == nil {
			// Сортируем только индексы
			indices = sorters.SortIndexed(indices, cfg)

			w := bufio.NewWriter(os.Stdout)
			lineBuf := make([]byte, 0, 1024)

			// Выводим строки, читая их по смещениям из файла
			for _, idx := range indices {
				if int(idx.Length) > cap(lineBuf) {
					lineBuf = make([]byte, idx.Length)
				}
				lineBuf = lineBuf[:idx.Length]

				// Переходим к началу строки в файле
				if _, err := f.Seek(idx.Offset, 0); err != nil {
					return err
				}
				if _, err := io.ReadFull(f, lineBuf); err != nil {
					return err
				}

				if _, err := w.Write(lineBuf); err != nil {
					return err
				}
				if _, err := w.Write([]byte{'\n'}); err != nil {
					return err
				}
			}
			return w.Flush()
		}
	}

	var r io.Reader

	// Определяем откуда пришли данные: стандартный ввод или файл
	if cfg.File == "" {
		r = os.Stdin
	} else {
		file, err := os.Open(cfg.File)
		if err != nil {
			return fmt.Errorf("cannot open file: %w", err)
		}
		defer file.Close()
		r = file
	}

	// Читаем все строки из стандартного ввода или файла в память
	lines, err := fileio.ReadLines(r)
	if err != nil {
		return err
	}

	// Если установлен флаг проверки, только проверяем порядок без сортировки
	if cfg.Check {
		return sorters.Check(lines, cfg)
	}

	// Выполняем сортировку
	sorted, err := sorters.Sort(lines, cfg)
	if err != nil {
		return err
	}

	return fileio.WriteLines(os.Stdout, sorted)
}
