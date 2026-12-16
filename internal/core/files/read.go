package files

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const binarySniffBytes = 8000

// ReadText reports binary files by their contents, before their size, so a large archive is not opened as text.
func ReadText(path string, maxBytes int64) (data []byte, binary bool, err error) {
	file, err := os.Open(path)

	if err != nil {
		return nil, false, err
	}

	defer file.Close()
	head := make([]byte, binarySniffBytes)
	n, err := io.ReadFull(file, head)

	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, false, err
	}

	if isBinary(head[:n]) {
		return nil, true, nil
	}

	if info, err := file.Stat(); err == nil && info.Size() > maxBytes {
		return nil, false, fmt.Errorf("%s is too large to open", filepath.Base(path))
	}

	rest, err := io.ReadAll(file)

	return append(head[:n], rest...), false, err
}

func isBinary(data []byte) bool {
	return bytes.IndexByte(data, 0) >= 0
}
