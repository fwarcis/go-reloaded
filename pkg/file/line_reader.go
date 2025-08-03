package file

import (
	"bufio"
	"os"

	"go-reloaded/pkg/error_"
)

type LineReader struct {
	file    *os.File
	scanner *bufio.Scanner
}

func NewLineReader(file *os.File) LineReader {
	return LineReader{
		file:    file,
		scanner: bufio.NewScanner(file),
	}
}

func (r *LineReader) Next() string {
	if !r.scanner.Scan() {
		return ""
	}

	error_.Check(r.scanner.Err())

	return r.scanner.Text()
}
