package alias_test

import (
	"testing"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	xargs "github.com/gloo-foo/cmd-xargs/alias"
)

// The alias package gives the names of the command package without their
// prefix. A wrong name compiles, so the test checks the effect of each name.
func TestAlias(t *testing.T) {
	pass := xargs.Exec(func([]string) gloo.Command[[]byte, []byte] { return patterns.Fail[[]byte](errRun) })
	tests := []struct {
		name, want string
		text       run.Input
		options    []xargs.Option
		isFailed   bool
	}{
		{name: "default", text: "a b\nc\n", want: "a b c\n"},
		{name: "Command", text: "a b\n", options: []xargs.Option{xargs.Command{"echo", "x"}}, want: "x a b\n"},
		{name: "Exec", text: "a\n", options: []xargs.Option{pass}, isFailed: true},
		{name: "MaxArgs", text: "a b c\n", options: []xargs.Option{xargs.MaxArgs(2)}, want: "a b\nc\n"},
		{
			name:    "MaxProcs",
			text:    "a b c\n",
			options: []xargs.Option{xargs.MaxArgs(1), xargs.MaxProcs(3)},
			want:    "a\nb\nc\n",
		},
		{
			name: "Replace", text: "a b\n", want: "<a b>\n",
			options: []xargs.Option{xargs.Command{"echo", "<@>"}, xargs.Replace("@")},
		},
		{name: "Null", text: "a  b\x00c\n", options: []xargs.Option{xargs.Null}, want: "a  b c\n"},
		{name: "NoNull", text: "a  b\n", options: []xargs.Option{xargs.Null, xargs.NoNull}, want: "a b\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(xargs.Xargs(tt.options...), tt.text)
			if got != tt.want || (err != nil) != tt.isFailed {
				t.Errorf("got %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

const errRun gloo.Error = "run"
