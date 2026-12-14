package files

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
)

const binarySniffBytes = 8000

func ReadText(path string, maxBytes int64) (data []byte, binary bool, err error) {
	info, err := os.Stat(path)

	if err == nil && info.Size() > maxBytes {
		err = fmt.Errorf("%s is too large to open", filepath.Base(path))
	}

	if err != nil {
		return nil, false, err
	}

	data, err = os.ReadFile(path)

	return data, err == nil && isBinary(data), err
}

func isBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), binarySniffBytes)], 0) >= 0
}
