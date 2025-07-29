package file

import (
	"os"

	"go-reloaded/pkg/error_"
)

type Reader struct {
	File *os.File
}

func CreateReader(path string) Reader {
	file, e := os.Open(path)
	error_.Check(e)

	return Reader{
		File: file,
	}
}

func (r *Reader) Next() string {
	buff := make([]byte, 1024)
	toRead, e := r.File.Read(buff)

	if e != nil && e.Error() == "EOF" {
		return ""
	}

	error_.Check(e)

	return string(buff[:toRead])
}
