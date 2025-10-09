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

func NewLineReader(f *os.File) LineReader {
	return LineReader{
		file:    f,
		scanner: bufio.NewScanner(f),
	}
}

func (r *LineReader) Next() string {
	if !r.scanner.Scan() {
		return ""
	}

	errors.PanicOnErr(r.scanner.Err())

	return r.scanner.Text()
}
