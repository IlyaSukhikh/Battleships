package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type InputReader struct {
	scanner *bufio.Scanner
	writer  io.Writer
}

func NewInputReader(r io.Reader, w io.Writer) *InputReader {
	return &InputReader{
		scanner: bufio.NewScanner(r),
		writer:  w,
	}
}

func (ir *InputReader) GetInputWithPrompt(prompt string) (string, error) {
	fmt.Fprint(ir.writer, prompt)
	if !ir.scanner.Scan() {
		if err := ir.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(ir.scanner.Text()), nil
}

func (ir *InputReader) Print(s any) {
	fmt.Fprint(ir.writer, s)
}

func (ir *InputReader) Printf(format string, a ...any) {
	fmt.Fprintf(ir.writer, format, a...)
}
