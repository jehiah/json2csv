package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"runtime"
	"strings"
	"unicode/utf8"
)

type LineReader interface {
	ReadBytes(delim byte) (line []byte, err error)
}

func main() {
	inputFile := flag.String("i", "", "/path/to/input.json (optional; default is stdin)")
	outputFile := flag.String("o", "", "/path/to/output.csv (optional; default is stdout)")
	outputDelim := flag.String("d", ",", "delimiter used for output values")
	nullValue := flag.String("null", "", "value to write for explicit JSON nulls (default is an empty field)")
	showVersion := flag.Bool("version", false, "print version string")
	printHeader := flag.Bool("p", false, "prints header to output")
	keys := StringArray{}
	flag.Var(&keys, "k", "fields to output")
	flag.Parse()

	if *showVersion {
		fmt.Printf("json2csv v%s (built w/%s)\n", VERSION, runtime.Version())
		return
	}

	var reader *bufio.Reader
	var writer *csv.Writer
	if *inputFile != "" {
		file, err := os.OpenFile(*inputFile, os.O_RDONLY, 0600)
		if err != nil {
			log.Printf("Error %s opening input file %v", err, *inputFile)
			os.Exit(1)
		}
		reader = bufio.NewReader(file)
	} else {
		reader = bufio.NewReader(os.Stdin)
	}

	if *outputFile != "" {
		file, err := os.OpenFile(*outputFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			log.Printf("Error %s opening output file %v", err, *outputFile)
			os.Exit(1)
		}
		writer = csv.NewWriter(file)
	} else {
		writer = csv.NewWriter(os.Stdout)
	}

	delim, _ := utf8.DecodeRuneInString(*outputDelim)
	writer.Comma = delim

	json2csv(reader, writer, keys, *printHeader, *nullValue)
}

func get_value(data map[string]interface{}, keyparts []string, nullValue string) string {
	if len(keyparts) > 1 {
		subdata, _ := data[keyparts[0]].(map[string]interface{})
		return get_value(subdata, keyparts[1:], nullValue)
	} else if v, ok := data[keyparts[0]]; ok {
		switch v := v.(type) {
		case nil:
			return nullValue
		case float64:
			if math.Mod(v, 1.0) == 0.0 {
				return fmt.Sprintf("%d", int(v))
			} else {
				return fmt.Sprintf("%f", v)
			}
		default:
			return fmt.Sprintf("%+v", v)
		}
	}

	return ""
}

func json2csv(r LineReader, w *csv.Writer, keys []string, printHeader bool, nullValue string) {
	var line []byte
	var err error
	line_count := 0

	var expanded_keys [][]string
	for _, key := range keys {
		expanded_keys = append(expanded_keys, strings.Split(key, "."))
	}

	for {
		if err == io.EOF {
			return
		}
		line, err = r.ReadBytes('\n')
		if err != nil {
			if err != io.EOF {
				log.Printf("Input ERROR: %s", err)
				break
			}
		}
		line_count++
		if len(line) == 0 {
			continue
		}

		if printHeader {
			err = w.Write(keys)
			if err != nil {
				log.Printf("ERROR Writing header: %s", err)
				break
			}
			w.Flush()
			printHeader = false
		}

		var data map[string]interface{}
		err = json.Unmarshal(line, &data)
		if err != nil {
			log.Printf("ERROR Decoding JSON at line %d: %s\n%s", line_count, err, line)
			continue
		}

		var record []string
		for _, expanded_key := range expanded_keys {
			record = append(record, get_value(data, expanded_key, nullValue))
		}

		err = w.Write(record)
		if err != nil {
			log.Printf("ERROR Writing record: %s", err)
			break
		}
		w.Flush()
		err = w.Error()
		if err != nil {
			log.Printf("ERROR Flushing record: %s", err)
			break
		}
	}
}
