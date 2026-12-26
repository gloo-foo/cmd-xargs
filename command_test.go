package command_test

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"

	command "github.com/gloo-foo/cmd-xargs"
)

// sourceOf returns the lines of text.
func sourceOf(text string) gloo.Source[[]byte] {
	var lines [][]byte
	for line := range strings.Lines(text) {
		lines = append(lines, []byte(strings.TrimSuffix(line, "\n")))
	}
	return gloo.SliceSource(lines)
}

// collect returns the output of a command and its errors.
func collect(t *testing.T, in gloo.Source[[]byte], options ...command.Option) (lines []string, failures []error) {
	t.Helper()
	for item := range gloo.From(t.Context(), in, command.Xargs(options...)).Chan() {
		if item.Error != nil {
			failures = append(failures, item.Error)
			continue
		}
		lines = append(lines, string(item.Value))
	}
	return lines, failures
}

// list outputs the arguments of a run as one quoted line.
func list(argv []string) gloo.Command[[]byte, []byte] {
	return gloo.FuncCommand[[]byte, []byte](func(context.Context, gloo.Stream[[]byte]) gloo.Stream[[]byte] {
		return gloo.StreamOf(fmt.Appendf(nil, "%q", argv))
	})
}

func TestXargs(t *testing.T) {
	seen := command.XargsExec(list)
	replaced := []command.Option{
		seen, command.XargsReplace("{}"), command.XargsCommand{"cp", "{}", "to/{}-{}"},
	}
	tests := []struct {
		name, text string
		options    []command.Option
		want       []string
	}{
		{
			name:    "X1 blanks and newlines",
			text:    " a \t b\n\nc\n",
			options: []command.Option{seen},
			want:    []string{`["a" "b" "c"]`},
		},
		{
			name:    "X1 other space is text",
			text:    "a\rb\vc\u00a0d\n",
			options: []command.Option{seen},
			want:    []string{`["a\rb\vc\u00a0d"]`},
		},
		{
			name: "X1 quotes", text: `'a "b' "c 'd" e"f g"'h i'j "" "\"` + "\n", options: []command.Option{seen},
			want: []string{`["a \"b" "c 'd" "ef gh ij" "" "\\"]`},
		},
		{
			name: "X1 backslashes", text: `a\ b \'c \\ \d` + "\n" + `e\` + "\nf g\n", options: []command.Option{seen},
			want: []string{`["a b" "'c" "\\" "d" "e\nf" "g"]`},
		},
		{
			name:    "X1 a backslash at the end",
			text:    `a\` + "\n",
			options: []command.Option{seen},
			want:    []string{`["a\n"]`},
		},
		{
			name: "X2 NUL", text: "a b\x00'c\nd\x00\x00e\n", options: []command.Option{seen, command.XargsNull},
			want: []string{`["a b" "'c\nd" "e"]`},
		},
		{
			name: "X2 an argument of 3 lines", text: "a\nb\nc\x00d\n", options: []command.Option{seen, command.XargsNull},
			want: []string{`["a\nb\nc" "d"]`},
		},
		{
			name:    "X2 NUL at the end",
			text:    "a\x00\nb\x00\n",
			options: []command.Option{seen, command.XargsNull},
			want:    []string{`["a" "\nb"]`},
		},
		{
			name: "X2 the last option counts", text: "a b\n",
			options: []command.Option{seen, command.XargsNull, command.XargsNoNull}, want: []string{`["a" "b"]`},
		},
		{
			name: "X3 groups", text: "a b c\nd e\n", options: []command.Option{seen, command.XargsMaxArgs(2)},
			want: []string{`["a" "b"]`, `["c" "d"]`, `["e"]`},
		},
		{
			name:    "X3 full groups",
			text:    "a b\n",
			options: []command.Option{seen, command.XargsMaxArgs(1)},
			want:    []string{`["a"]`, `["b"]`},
		},
		{
			name:    "X3 no limit",
			text:    "a b\n",
			options: []command.Option{seen, command.XargsMaxArgs(-1)},
			want:    []string{`["a" "b"]`},
		},
		{name: "X3 no arguments", text: " \n\n", options: []command.Option{seen}},
		{
			name: "X3 the command comes first", text: "a b\n", options: []command.Option{seen, command.XargsCommand{"rm", "-f"}},
			want: []string{`["rm" "-f" "a" "b"]`},
		},
		{
			name: "X4 replace", text: "  a 'b  c' \n \t\nd\n", options: replaced,
			want: []string{`["cp" "a b  c " "to/a b  c -a b  c "]`, `["cp" "d" "to/d-d"]`},
		},
		{
			name: "X4 replace with NUL", text: " a\nb\x00c\n", options: slices.Concat(replaced, []command.Option{command.XargsNull}),
			want: []string{`["cp" " a\nb" "to/ a\nb- a\nb"]`, `["cp" "c" "to/c-c"]`},
		},
		{
			name:    "X4 replace without a command",
			text:    "a b\nc\n",
			options: []command.Option{command.XargsReplace("{}")},
			want:    []string{"a b", "c"},
		},
		{name: "X5 echo", text: "a  b\nc\n", want: []string{"a b c"}},
		{name: "X5 echo of a newline", text: "a\\\nb c\n", want: []string{"a", "b c"}},
		{
			name: "a program", text: "b a\n", options: []command.Option{command.XargsCommand{"printf", `<%s>\n`}},
			want: []string{"<b>", "<a>"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, failures := collect(t, sourceOf(tt.text), tt.options...)
			if failures != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v, want %q", got, failures, tt.want)
			}
		})
	}
}

func TestXargs_Size(t *testing.T) {
	const limit = 128 << 10
	half := strings.Repeat("a", limit/2-3) // with "cc" and 3 ends, 2 of them are 1 byte too long
	tests := []struct {
		name, text string
		want       []int
		maxArgs    command.XargsMaxArgs
	}{
		{name: "too long by 1 byte", text: half + " " + half + "aa b\n", want: []int{1, 2}},
		{name: "the exact size", text: half + " " + half + "a b\n", want: []int{2, 1}},
		{name: "the first argument is too long", text: half + half + "aaaaaa b\n", want: []int{1, 1}},
		{name: "a full group", text: half + " " + half[2:] + " b c\n", maxArgs: 2, want: []int{2, 2}},
		{name: "one argument that is too long", text: "b " + half + half + "aaaaaa b\n", want: []int{1, 1, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []int
			count := command.XargsExec(func(argv []string) gloo.Command[[]byte, []byte] {
				got = append(got, len(argv)-1)
				return list(nil)
			})
			_, failures := collect(t, sourceOf(tt.text), count, command.XargsCommand{"cc"}, tt.maxArgs)
			if failures != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got runs with %v arguments, %v, want %v", got, failures, tt.want)
			}
		})
	}
}

func TestXargs_FailedRun(t *testing.T) {
	script := command.XargsCommand{"sh", "-c", `echo "$1"; test "$1" != a`, "sh"}
	got, failures := collect(t, sourceOf("a b\n"), script, command.XargsMaxArgs(1))
	if !slices.Equal(got, []string{"a", "b"}) || len(failures) != 1 || !errors.Is(failures[0], patterns.ErrSubprocess) {
		t.Errorf("got %q and %v, want both lines and ErrSubprocess", got, failures)
	}
}

// broken is a source that fails between 2 lines.
type broken struct{ err error }

func (b broken) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, sendErr func(error)) {
		send([]byte("a b c"))
		sendErr(b.err)
		send([]byte("d e"))
	})
}

func TestXargs_FailedInput(t *testing.T) {
	wrong := errors.New("wrong")
	tests := []struct {
		in   gloo.Source[[]byte]
		want error
		name string
	}{
		{name: "error of the input", in: broken{wrong}, want: wrong},
		{name: "single quote", in: sourceOf("a b c\nd 'e\nf' g\n"), want: command.ErrQuote},
		{name: "double quote", in: sourceOf("a b c\nd e\"\nf g\n"), want: command.ErrQuote},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, failures := collect(t, tt.in, command.XargsMaxArgs(2))
			if len(failures) != 1 || !errors.Is(failures[0], tt.want) || got[0] != "a b" ||
				slices.Contains(got, "f g") {
				t.Errorf("got %q and %v, want no run after the error %v", got, failures, tt.want)
			}
		})
	}
}

// together returns a command for runs that wait until 2 of them are active.
func together(active *atomic.Int32) command.XargsExec {
	both := make(chan struct{})
	return func(argv []string) gloo.Command[[]byte, []byte] {
		return gloo.FuncCommand[[]byte, []byte](func(ctx context.Context, _ gloo.Stream[[]byte]) gloo.Stream[[]byte] {
			if active.Add(1) == 2 {
				close(both)
			}
			return gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, _ func(error)) {
				select {
				case <-both:
				case <-time.After(10 * time.Second):
				}
				send([]byte(argv[0]))
			})
		})
	}
}

func TestXargs_MaxProcs(t *testing.T) {
	var active atomic.Int32
	start := time.Now()
	got, failures := collect(t, sourceOf("a b c d\n"),
		command.XargsMaxArgs(1), command.XargsMaxProcs(2), together(&active))
	if failures != nil || !slices.Equal(got, []string{"a", "b", "c", "d"}) || active.Load() != 4 {
		t.Errorf("got %q, %v, want each argument in order", got, failures)
	}
	if time.Since(start) > 9*time.Second {
		t.Error("the runs were not active at the same time")
	}
}

func TestXargs_OneRunAtATime(t *testing.T) {
	var active, most atomic.Int32
	alone := command.XargsExec(func([]string) gloo.Command[[]byte, []byte] {
		return gloo.FuncCommand[[]byte, []byte](func(ctx context.Context, _ gloo.Stream[[]byte]) gloo.Stream[[]byte] {
			most.Store(max(most.Load(), active.Add(1)))
			return gloo.Generate(ctx, func(context.Context, func([]byte) bool, func(error)) {
				time.Sleep(time.Millisecond)
				active.Add(-1)
			})
		})
	})
	if _, failures := collect(t, sourceOf("a b c d\n"), command.XargsMaxArgs(1), alone); failures != nil ||
		most.Load() != 1 {
		t.Errorf("got %d runs at a time, %v, want 1", most.Load(), failures)
	}
}

// endless is a source of the line "a" without an end. It closes stopped when it
// stops.
type endless struct{ stopped chan struct{} }

func (e endless) Stream(ctx context.Context) gloo.Stream[[]byte] {
	return gloo.Generate(ctx, func(_ context.Context, send func([]byte) bool, _ func(error)) {
		defer close(e.stopped)
		for send([]byte("a")) {
		}
	})
}

func TestXargs_StopsWithTheConsumer(t *testing.T) {
	tests := []struct {
		name    string
		program command.XargsCommand
	}{
		{name: "runs that end"},
		{name: "runs without an end", program: command.XargsCommand{"sh", "-c", "while :; do echo a; done"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := endless{stopped: make(chan struct{})}
			runs := command.Xargs(tt.program, command.XargsMaxArgs(1), command.XargsMaxProcs(2))
			got, err := gloo.From(t.Context(), in, gloo.Pipe(runs, patterns.Take[[]byte](2))).Collect()
			if err != nil || len(got) != 2 {
				t.Errorf("got %q, %v, want 2 lines", got, err)
			}
			select {
			case <-in.stopped:
			case <-time.After(10 * time.Second):
				t.Error("the input did not stop")
			}
		})
	}
}

func TestXargs_LeavesNoGoroutine(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 20 {
		in := endless{stopped: make(chan struct{})}
		runs := command.Xargs(command.XargsMaxArgs(1), command.XargsMaxProcs(2))
		if _, err := gloo.From(t.Context(), in, gloo.Pipe(runs, patterns.Take[[]byte](2))).Collect(); err != nil {
			t.Fatal(err)
		}
	}
	for end := time.Now().Add(10 * time.Second); runtime.NumGoroutine() > before; time.Sleep(time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("%d goroutines stay after 20 runs", runtime.NumGoroutine()-before)
		}
	}
}
