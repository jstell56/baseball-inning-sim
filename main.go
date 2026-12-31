package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// maxInputLineBytes caps per-line memory usage when reading untrusted stdin.
const maxInputLineBytes = 64 * 1024

func main() {
	if err := run(os.Stdin, os.Stdout, os.Stderr); err != nil {
		os.Exit(1)
	}
}

func run(r io.Reader, stdout, stderr io.Writer) error {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 4096), maxInputLineBytes)

	var (
		lineNum   int
		hadErrors bool
	)

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		res, err := SimulateInning(line)
		if err != nil {
			fmt.Fprintf(stderr, "line %d: %v\n", lineNum, err)
			hadErrors = true
			continue
		}
		fmt.Fprintln(stdout, res)
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(stderr, "reading standard input: %v\n", err)
		return err
	}
	if hadErrors {
		return errors.New("one or more input lines were invalid")
	}
	return nil
}
