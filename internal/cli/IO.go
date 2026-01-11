package cli

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type Cli struct {
	scanner *bufio.Scanner
	writer  io.Writer
}

func NewInputReader(r io.Reader, w io.Writer) *Cli {
	return &Cli{
		scanner: bufio.NewScanner(r),
		writer:  w,
	}
}

func (ir *Cli) GetInputWithPrompt(prompt string) (string, error) {
	fmt.Fprint(ir.writer, prompt)
	if !ir.scanner.Scan() {
		if err := ir.scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(ir.scanner.Text()), nil
}

func (ir *Cli) Print(s any) {
	fmt.Fprint(ir.writer, s)
}

func (ir *Cli) Printf(format string, a ...any) {
	fmt.Fprintf(ir.writer, format, a...)
}
