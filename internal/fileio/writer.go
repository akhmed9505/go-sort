package fileio

import (
	"bufio"
	"io"
)

// WriteLines записывает строки в w.
func WriteLines(w io.Writer, lines []string) error {
	bw := bufio.NewWriter(w)
	for _, line := range lines {
		_, err := bw.WriteString(line + "\n")
		if err != nil {
			return err
		}
	}
	return bw.Flush()
}
