package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
)

// rowReader keeps line-based error recovery for JSON lines and streams
// individual array elements through the same object-to-CSV conversion.
type rowReader struct {
	input   *bufio.Reader
	started bool
	array   *json.Decoder
}

func (r *rowReader) next() ([]byte, error) {
	if !r.started {
		for {
			c, err := r.input.ReadByte()
			if err != nil {
				return nil, err
			}
			if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
				continue
			}
			if err := r.input.UnreadByte(); err != nil {
				return nil, err
			}
			if c == '[' {
				r.array = json.NewDecoder(r.input)
				if _, err := r.array.Token(); err != nil {
					return nil, err
				}
			}
			r.started = true
			break
		}
	}
	if r.array == nil {
		return r.input.ReadBytes('\n')
	}
	if !r.array.More() {
		if _, err := r.array.Token(); err != nil {
			if err == io.EOF {
				return nil, io.ErrUnexpectedEOF
			}
			return nil, err
		}
		if _, err := r.array.Token(); err != io.EOF {
			if err != nil {
				return nil, err
			}
			return nil, errors.New("unexpected data after JSON array")
		}
		return nil, io.EOF
	}
	var row json.RawMessage
	err := r.array.Decode(&row)
	return row, err
}
