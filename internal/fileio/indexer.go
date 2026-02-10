package fileio

import (
	"bufio"
	"bytes"
	"fmt"
	"io"

	"go-sort/internal/config"
	"go-sort/internal/strutil"
)

// LineIDX хранит метаданные строки, такие как: ключ для сортировки, смещение в файле и длину.
type LineIDX struct {
	Key    string
	Offset int64
	Length int
	Index  int
}

// IndexFile индексирует источник данных, извлекая ключи и сохраняя смещения.
func IndexFile(rs io.ReadSeeker, cfg *config.Config) ([]LineIDX, error) {
	// На всякий случай сбрасываем позицию в начало.
	if _, err := rs.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seek error: %w", err)
	}

	r := bufio.NewReader(rs)
	var offset int64 = 0
	records := make([]LineIDX, 0, 1000)
	index := 0

	for {
		lineBytes, err := r.ReadBytes('\n')
		if err != nil && len(lineBytes) == 0 {
			break
		}

		// Длина прочитанного куска (включая \n)
		chunkLen := len(lineBytes)

		// Извлекаем строку без \n и \r для ключа
		lineStr := string(bytes.TrimRight(lineBytes, "\r\n"))

		key := lineStr
		if cfg.Column > 0 {
			key = strutil.ExtractColumn(lineStr, cfg.Delimiter, cfg.Column)
		}

		records = append(records, LineIDX{
			Key:    key,
			Offset: offset,
			Length: len(lineStr),
			Index:  index,
		})

		offset += int64(chunkLen)
		index++

		if err != nil { // Конец файла
			break
		}
	}

	return records, nil
}
