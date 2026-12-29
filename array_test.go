package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"io"
	"strings"
	"testing"
)

func TestJSONArray(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"compact", `[{"a":{"b":"one"}},{"a":{"b":"two"}}]`, "a.b\none\ntwo\n"},
		{"multiline", " \n[\n" + `{"a":{"b":"a,b"}},` + "\n" + `{"a":{"b":2}}` + "\n]\n", "a.b\n\"a,b\"\n2\n"},
		{"empty", "[]", ""},
		{"lines", "{\"a\":{\"b\":1}}\n{\"a\":{\"b\":2}}", "a.b\n1\n2\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			json2csv(bufio.NewReader(strings.NewReader(tc.input)), csv.NewWriter(&output), []string{"a.b"}, true)
			if got := output.String(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestInvalidArrayEnding(t *testing.T) {
	for _, input := range []string{`[{}`, `[{}] {}`, `[{},]`} {
		rows := rowReader{input: bufio.NewReader(strings.NewReader(input))}
		if _, err := rows.next(); err != nil {
			t.Fatal(err)
		}
		if _, err := rows.next(); err == nil || err == io.EOF {
			t.Errorf("%q: expected an input error, got %v", input, err)
		}
	}
}
