package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type options struct {
	key       string
	timeField string
	out       string
	files     []string
	help      bool
}

const usage = `usage: jmerge [--key field] [--time field] [--out path] FILE...

Merge JSONL files by key, keeping the record with the newest timestamp.
Defaults: --key id --time updated_at. Output goes to stdout unless --out is set.
`

func parseArgs(args []string) (options, error) {
	opt := options{key: "id", timeField: "updated_at"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--key":
			i++
			if i >= len(args) {
				return opt, errors.New("missing value for --key")
			}
			opt.key = args[i]
		case strings.HasPrefix(arg, "--key="):
			opt.key = strings.TrimPrefix(arg, "--key=")
		case arg == "--time":
			i++
			if i >= len(args) {
				return opt, errors.New("missing value for --time")
			}
			opt.timeField = args[i]
		case strings.HasPrefix(arg, "--time="):
			opt.timeField = strings.TrimPrefix(arg, "--time=")
		case arg == "--out":
			i++
			if i >= len(args) {
				return opt, errors.New("missing value for --out")
			}
			opt.out = args[i]
		case strings.HasPrefix(arg, "--out="):
			opt.out = strings.TrimPrefix(arg, "--out=")
		case arg == "-h" || arg == "--help":
			opt.help = true
		case strings.HasPrefix(arg, "-"):
			return opt, fmt.Errorf("unknown flag %s", arg)
		default:
			opt.files = append(opt.files, arg)
		}
	}
	if opt.help {
		return opt, nil
	}
	if opt.key == "" {
		return opt, errors.New("key field must not be empty")
	}
	if len(opt.files) == 0 {
		return opt, errors.New("at least one JSONL file is required")
	}
	return opt, nil
}

func readJSONL(path string) ([]Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	var records []Record
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		dec := json.NewDecoder(strings.NewReader(text))
		dec.UseNumber()
		var rec Record
		if err := dec.Decode(&rec); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		if err := ensureEOF(dec); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, line, err)
		}
		records = append(records, rec)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return records, nil
}

func ensureEOF(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return errors.New("multiple JSON values on one line")
		}
		return err
	}
	return nil
}

func writeJSONL(w io.Writer, records []Record) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	for _, rec := range records {
		if err := enc.Encode(rec); err != nil {
			return err
		}
	}
	return nil
}

func run(args []string, stdout io.Writer) error {
	opt, err := parseArgs(args)
	if err != nil {
		return err
	}
	if opt.help {
		_, err := fmt.Fprint(stdout, usage)
		return err
	}
	var records []Record
	for _, path := range opt.files {
		part, err := readJSONL(path)
		if err != nil {
			return err
		}
		records = append(records, part...)
	}
	merged, err := Merge(records, opt.key, opt.timeField)
	if err != nil {
		return err
	}
	if opt.out == "" {
		return writeJSONL(stdout, merged)
	}
	f, err := os.Create(opt.out)
	if err != nil {
		return err
	}
	if err := writeJSONL(f, merged); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "jmerge:", err)
		os.Exit(1)
	}
}
