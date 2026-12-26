package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Xargs].
type Option = gloo.Option[Settings]

type (
	// XargsCommand is the program to run, with its first arguments.
	XargsCommand []string
	// XargsExec returns the command for one run, from the XargsCommand and the
	// arguments of the run. It replaces the program by a command of this
	// process. The value nil has no effect.
	XargsExec func(argv []string) gloo.Command[[]byte, []byte]
	// XargsMaxArgs is the most arguments for one run (-n). A number less than 1
	// is no limit, which is the default.
	XargsMaxArgs int
	// XargsReplace is the text in the XargsCommand that stands for the argument
	// (-I). The empty text has no effect, which is the default.
	XargsReplace string
	// XargsMaxProcs is the most runs at the same time (-P). A number less than 1
	// is 1, which is the default.
	XargsMaxProcs int

	xargsNull bool
)

const (
	// XargsNull ends each argument at a NUL character (-0).
	XargsNull xargsNull = true
	// XargsNoNull ends each argument at a blank or a newline. It is the default.
	XargsNoNull xargsNull = false
)

// Settings is what the options of one [Xargs] call select.
type Settings struct {
	exec     XargsExec
	replace  XargsReplace
	command  XargsCommand
	maxArgs  XargsMaxArgs
	maxProcs XargsMaxProcs
	isNull   xargsNull
}

// Configure returns the settings with v in effect.
func (v XargsCommand) Configure(s Settings) Settings { s.command = v; return s }

// Configure returns the settings with v in effect.
func (v XargsExec) Configure(s Settings) Settings { s.exec = v; return s }

// Configure returns the settings with v in effect.
func (v XargsMaxArgs) Configure(s Settings) Settings { s.maxArgs = v; return s }

// Configure returns the settings with v in effect.
func (v XargsReplace) Configure(s Settings) Settings { s.replace = v; return s }

// Configure returns the settings with v in effect.
func (v XargsMaxProcs) Configure(s Settings) Settings { s.maxProcs = v; return s }

// Configure returns the settings with v in effect.
func (v xargsNull) Configure(s Settings) Settings { s.isNull = v; return s }
