package command

import (
	"bytes"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// ErrQuote reports a quote without a partner in its line.
const ErrQuote gloo.Error = "xargs: unmatched quote"

// arguments cuts lines into arguments.
func (s Settings) arguments() gloo.Command[[]byte, string] {
	if s.isNull {
		return patterns.Scan(untilNull)
	}
	return patterns.Scan(func() (func([]byte) ([]string, error), func() ([]string, error)) {
		current := lexer{isWholeLine: s.replace != ""}
		step := func(line []byte) ([]string, error) {
			next, err := current.read(line)
			if err != nil {
				return nil, err
			}
			current = next.emptied()
			return next.ended, nil
		}
		return step, func() ([]string, error) { return current.end().ended, nil }
	})
}

// untilNull returns steps that cut lines at each NUL character. An argument can
// have more lines. The end of the input ends the last argument, without its
// last newline.
func untilNull() (func([]byte) ([]string, error), func() ([]string, error)) {
	var open []byte
	step := func(line []byte) ([]string, error) {
		parts := bytes.Split(line, []byte{0})
		last := len(parts) - 1
		var ended []string
		for _, part := range parts[:last] {
			ended = appendFilled(ended, append(open, part...))
			open = nil
		}
		open = append(append(open, parts[last]...), '\n')
		return ended, nil
	}
	return step, func() ([]string, error) {
		return appendFilled(nil, bytes.TrimSuffix(open, []byte{'\n'})), nil
	}
}

// appendFilled appends an argument that is not empty.
func appendFilled(arguments []string, argument []byte) []string {
	if len(argument) == 0 {
		return arguments
	}
	return append(arguments, string(argument))
}

// lexer cuts lines into arguments. It is a value: each step returns the next
// one.
type lexer struct {
	ended       []string
	text        []byte // the open argument
	isOpen      bool
	isWholeLine bool // blanks do not end an argument
}

// read reads a line. The argument at its end stays open after a backslash.
func (l lexer) read(line []byte) (lexer, error) {
	for len(line) > 0 {
		var err error
		if l, line, err = l.next(line); err != nil {
			return l, err
		}
		if line == nil {
			return l, nil
		}
	}
	return l.end(), nil
}

// next reads one character or quoted text. It returns the rest of the line, or
// nil if the argument goes on in the next line.
func (l lexer) next(line []byte) (lexer, []byte, error) {
	rest := line[1:]
	switch c := line[0]; {
	case c == '"' || c == '\'':
		return l.quoted(rest, line[:1])
	case c == '\\' && len(rest) == 0:
		return l.with([]byte{'\n'}), nil, nil
	case c == '\\':
		return l.with(rest[:1]), rest[1:], nil
	case (c == ' ' || c == '\t') && (!l.isWholeLine || !l.isOpen):
		return l.end(), rest, nil
	default:
		return l.with(line[:1]), rest, nil
	}
}

// quoted reads up to the next quote.
func (l lexer) quoted(line, quote []byte) (lexer, []byte, error) {
	text, rest, isClosed := bytes.Cut(line, quote)
	if !isClosed {
		return l, nil, ErrQuote
	}
	return l.with(text), rest, nil
}

// with adds text to the open argument.
func (l lexer) with(text []byte) lexer {
	l.text, l.isOpen = append(l.text, text...), true
	return l
}

// end ends the open argument, if there is one.
func (l lexer) end() lexer {
	if l.isOpen {
		l.ended = append(l.ended, string(l.text))
	}
	l.text, l.isOpen = nil, false
	return l
}

// emptied returns the lexer without the arguments that have ended.
func (l lexer) emptied() lexer { l.ended = nil; return l }
