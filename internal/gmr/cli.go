package gmr

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

const usage = `Usage: gmr [options] [number]

Move the most recently created files from one directory to another directory.

Arguments:
  number             Number of files to move (default: 1)

Options:
  -f, --from <dir>   Directory to move files from (default: ~/Downloads)
  -t, --to <dir>     Directory to move files to (default: .)
  -a, --all          Include hidden files (names that start with ".")
      --force        Overwrite files in the destination that have the same name
      --show         Show the files that would be moved; move nothing
      --version      Show the version
  -h, --help         Show this help

Only regular files are moved. Directories are never moved. If the source
directory holds fewer files than requested, or a destination name is taken,
gmr moves nothing and exits with an error.
`

// Exit codes.
const (
	exitOK    = 0
	exitError = 1 // the move failed
	exitUsage = 2 // the command line was not valid
)

// errVersion reports that the user asked for the version.
var errVersion = errors.New("version requested")

// Main runs the CLI with the process arguments and exits.
func Main() {
	os.Exit(Run(os.Args[1:], os.Stdout, os.Stderr))
}

// Run runs the CLI and returns the exit code. It prints the destination path
// of each moved file to stdout, one path per line, newest first. With --show,
// it moves nothing and prints the source path of each file instead.
func Run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(stdout, usage)
		return exitOK
	}
	if errors.Is(err, errVersion) {
		fmt.Fprintf(stdout, "gmr %s\n", Version())
		return exitOK
	}
	if err != nil {
		fmt.Fprintf(stderr, "gmr: %v\nRun 'gmr --help' for usage.\n", err)
		return exitUsage
	}

	moved, err := Move(opts)
	for _, path := range moved {
		fmt.Fprintln(stdout, path)
	}
	if err != nil {
		fmt.Fprintf(stderr, "gmr: %v\n", err)
		return exitError
	}
	return exitOK
}

// parseArgs parses the command line. Options and the number argument can be in
// any order: `gmr 3 -t ..` and `gmr -t .. 3` are equal.
func parseArgs(args []string) (Options, error) {
	opts := Options{To: ".", Number: 1}

	flags := flag.NewFlagSet("gmr", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&opts.From, "f", "", "")
	flags.StringVar(&opts.From, "from", "", "")
	flags.StringVar(&opts.To, "t", opts.To, "")
	flags.StringVar(&opts.To, "to", opts.To, "")
	flags.BoolVar(&opts.All, "a", false, "")
	flags.BoolVar(&opts.All, "all", false, "")
	flags.BoolVar(&opts.Force, "force", false, "")
	flags.BoolVar(&opts.Show, "show", false, "")
	showVersion := flags.Bool("version", false, "")

	// The `flag` package stops at the first argument that is not an option.
	// Collect that argument and continue with the remaining arguments.
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			return Options{}, err
		}
		if flags.NArg() == 0 {
			break
		}
		positional = append(positional, flags.Arg(0))
		args = flags.Args()[1:]
	}
	if *showVersion {
		return Options{}, errVersion
	}

	switch len(positional) {
	case 0:
	case 1:
		number, err := strconv.Atoi(positional[0])
		if err != nil || number < 1 {
			return Options{}, fmt.Errorf("number must be a whole number of 1 or more, got %q", positional[0])
		}
		opts.Number = number
	default:
		return Options{}, fmt.Errorf("expected at most one number, got %d arguments: %q", len(positional), positional)
	}

	if opts.From == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Options{}, fmt.Errorf("cannot find the home directory for the default --from: %w", err)
		}
		opts.From = filepath.Join(home, "Downloads")
	}
	return opts, nil
}
