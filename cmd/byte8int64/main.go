package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	filePath := flag.String("file", "../base60/base10number.txt", "Path to file containing 8 decimal byte values per line")
	flag.Parse()

	file, err := os.Open(*filePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error opening file %q: %v\n", *filePath, err)
		os.Exit(1)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) != 8 {
			fmt.Fprintf(os.Stderr, "line %d: expected 8 byte values, got %d\n", lineNumber, len(fields))
			os.Exit(1)
		}

		var value uint64
		for _, field := range fields {
			parsed, parseErr := strconv.ParseUint(field, 10, 8)
			if parseErr != nil {
				fmt.Fprintf(os.Stderr, "line %d: invalid byte value %q: %v\n", lineNumber, field, parseErr)
				os.Exit(1)
			}

			value = (value << 8) | parsed
		}

		fmt.Println(value)
	}

	if err = scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "error reading file %q: %v\n", *filePath, err)
		os.Exit(1)
	}
}
