package framing

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func Write(w io.Writer, v any) error {
	body, err := json.Marshal(v)

	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)

	return err
}

func Read(r *bufio.Reader) ([]byte, error) {
	headers, err := readHeaders(r)

	if err != nil {
		return nil, err
	}

	length, err := strconv.Atoi(headers["Content-Length"])

	if err != nil {
		return nil, fmt.Errorf("bad Content-Length %q", headers["Content-Length"])
	}

	body := make([]byte, length)
	_, err = io.ReadFull(r, body)

	return body, err
}

func readHeaders(r *bufio.Reader) (map[string]string, error) {
	headers := map[string]string{}

	for {
		line, err := r.ReadString('\n')

		if err != nil {
			return nil, err
		}

		name, value, found := strings.Cut(strings.TrimSpace(line), ":")

		if !found {
			return headers, nil
		}

		headers[name] = strings.TrimSpace(value)
	}
}
