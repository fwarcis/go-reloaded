package files

import (
	"bufio"
	"os"

	"go-reloaded/pkg/errors"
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

	errors.Check(r.scanner.Err())

	return r.scanner.Text()
}
