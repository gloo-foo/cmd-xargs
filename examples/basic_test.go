package xargs_test

import (
	"os"

	gloo "github.com/gloo-foo/framework"

	xargs "github.com/gloo-foo/cmd-xargs/alias"
)

// run writes the output of xargs for 2 lines.
func run(options ...xargs.Option) {
	lines := gloo.SliceSource([][]byte{[]byte("one two"), []byte("'three four'")})
	if _, err := gloo.Run(lines, gloo.ByteWriteTo(os.Stdout), xargs.Xargs(options...)); err != nil {
		panic(err)
	}
}

func ExampleXargs() {
	// xargs
	run()
	// Output:
	// one two three four
}

func ExampleXargs_maxArgs() {
	// xargs -n 1 echo item:
	run(xargs.MaxArgs(1), xargs.Command{"echo", "item:"})
	// Output:
	// item: one
	// item: two
	// item: three four
}

func ExampleXargs_replace() {
	// xargs -I {} echo '<{}>'
	run(xargs.Replace("{}"), xargs.Command{"echo", "<{}>"})
	// Output:
	// <one two>
	// <three four>
}
