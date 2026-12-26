// Package alias provides unprefixed names for xargs command flags.
//
//	import xargs "github.com/gloo-foo/cmd-xargs/alias"
//	xargs.Xargs(xargs.Command{"rm", "-f"}, xargs.MaxArgs(2))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-xargs"
)

// Option is one setting of [Xargs].
type Option = command.Option

// Xargs runs a command with arguments from its input; see the command package.
func Xargs(options ...Option) gloo.Command[[]byte, []byte] { return command.Xargs(options...) }

type (
	// Command is the program to run, with its first arguments.
	Command = command.XargsCommand
	// Exec returns the command for one run.
	Exec = command.XargsExec
	// MaxArgs is the -n flag.
	MaxArgs = command.XargsMaxArgs
	// Replace is the -I flag.
	Replace = command.XargsReplace
	// MaxProcs is the -P flag.
	MaxProcs = command.XargsMaxProcs
)

const (
	// Null is the -0 flag.
	Null = command.XargsNull
	// NoNull is the default.
	NoNull = command.XargsNoNull
)
