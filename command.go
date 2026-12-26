// Package command provides xargs, which runs a command with arguments from its
// input.
package command

import (
	"bytes"
	"context"
	"slices"
	"strings"

	"github.com/destel/rill"
	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Xargs cuts its input into arguments, and runs a command for each group of
// them. Its output is the output of the runs, in the order of the arguments.
//
//   - X1: Blanks (spaces and tabs) and newlines separate the arguments. A
//     backslash makes the character after it a part of the argument, and so do
//     two quotes of one kind for the text between them. A quote without a
//     partner in its line fails with ErrQuote, and no argument of the line counts.
//   - X2: With XargsNull (-0), only NUL characters separate the arguments, and an
//     empty argument has no effect.
//   - X3: Each run gets as many arguments as possible: up to XargsMaxArgs (-n),
//     and up to 128 KiB for the whole command. There is no run without
//     arguments.
//   - X4: With XargsReplace (-I), each line is one argument, without the blanks
//     at its start. Each run gets one argument, in each place of the
//     XargsCommand that has the text of XargsReplace. A blank line has no effect.
//   - X5: Without an XargsCommand, a run outputs its arguments with spaces
//     between them, as echo does.
//   - X6: Up to XargsMaxProcs (-P) runs are active at the same time.
//   - X7: If a run fails, the next ones go on. If the input fails, or cannot be
//     cut into arguments, no other run starts.
func Xargs(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{}, options...)
	groups := gloo.Pipe(gloo.Pipe(s.arguments(), s.groups()), patterns.Until(untilError))
	return gloo.Pipe(groups, s.runs())
}

// untilError returns a step that passes each group on. [patterns.Until] ends
// at the first error, so no run starts after one.
func untilError() func([]string) ([][]string, error) {
	return func(group []string) ([][]string, error) { return [][]string{group}, nil }
}

// maxCommandSize is the most bytes of one command, with one more byte for each
// argument. It is the limit of GNU xargs. Each system accepts a command of this
// size.
const maxCommandSize = 128 << 10

// sizeOf returns the bytes that arguments use of maxCommandSize.
func sizeOf(arguments []string) int {
	size := len(arguments)
	for _, argument := range arguments {
		size += len(argument)
	}
	return size
}

// groups collects the arguments of each run.
func (s Settings) groups() gloo.Command[string, []string] {
	return patterns.Scan(func() (func(string) ([][]string, error), func() ([][]string, error)) {
		var group []string
		room := maxCommandSize - sizeOf(s.command)
		left := room
		step := func(argument string) ([][]string, error) {
			var ended [][]string
			size := sizeOf([]string{argument})
			if left < size {
				ended, group, left = asOutput(group), nil, room
			}
			group, left = append(group, argument), left-size
			if s.isFull(group) {
				ended, group, left = append(ended, group), nil, room
			}
			return ended, nil
		}
		return step, func() ([][]string, error) { return asOutput(group), nil }
	})
}

// isFull reports whether a group has the most arguments for one run.
func (s Settings) isFull(group []string) bool {
	return s.replace != "" || len(group) == int(s.maxArgs)
}

// asOutput returns a group as the output of a step: nothing if it is empty.
func asOutput(group []string) [][]string {
	if len(group) == 0 {
		return nil
	}
	return [][]string{group}
}

// runs runs the command for each group.
func (s Settings) runs() gloo.Command[[]string, []byte] {
	run := s.runner()
	return gloo.FuncCommand[[]string, []byte](func(ctx context.Context, in gloo.Stream[[]string]) gloo.Stream[[]byte] {
		return gloo.GenerateFrom(ctx, in, func(ctx context.Context, send func([]byte) bool, sendErr func(error)) {
			start := func(group []string) <-chan rill.Try[[]byte] {
				return run(s.argv(group)).Execute(ctx, gloo.StreamOf[[]byte]()).Chan()
			}
			output := rill.OrderedFlatMap(in.Chan(), max(1, int(s.maxProcs)), start)
			defer rill.Discard(output)
			forward(output, send, sendErr)
		})
	})
}

// forward sends each item of output until the consumer stops.
func forward(output <-chan rill.Try[[]byte], send func([]byte) bool, sendErr func(error)) {
	for item := range output {
		if item.Error != nil {
			sendErr(item.Error)
			continue
		}
		if !send(item.Value) {
			return
		}
	}
}

// argv returns the command for a group of arguments.
func (s Settings) argv(group []string) []string {
	if s.replace == "" || len(s.command) == 0 {
		return slices.Concat(s.command, group)
	}
	argv := make([]string, len(s.command))
	for i, word := range s.command {
		argv[i] = strings.ReplaceAll(word, string(s.replace), group[0])
	}
	return argv
}

// runner returns what makes the command of a run.
func (s Settings) runner() XargsExec {
	switch {
	case s.exec != nil:
		return s.exec
	case len(s.command) == 0:
		return echo
	default:
		return program
	}
}

// program returns a command that runs a program.
func program(argv []string) gloo.Command[[]byte, []byte] {
	return patterns.Subprocess(patterns.Process{
		Name: patterns.ProcessName(argv[0]),
		Args: patterns.Strings[patterns.ProcessArg](argv[1:]),
	})
}

// echo returns a command that outputs arguments with spaces between them.
func echo(argv []string) gloo.Command[[]byte, []byte] {
	lines := bytes.Split([]byte(strings.Join(argv, " ")), []byte{'\n'})
	return gloo.FuncCommand[[]byte, []byte](func(context.Context, gloo.Stream[[]byte]) gloo.Stream[[]byte] {
		return gloo.StreamOf(lines...)
	})
}
