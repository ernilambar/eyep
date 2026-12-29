package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/spf13/pflag"
)

//go:embed VERSION
var versionFile string

// version comes from the VERSION file, the single source of truth for releases.
var version = strings.TrimSpace(versionFile)

func main() {
	os.Exit(run(os.Args, os.Stdout, os.Stderr))
}

// usage writes the help message to w.
func usage(w io.Writer, prog string) {
	fmt.Fprintf(w, `Usage: %s [FLAGS] [IP_ADDRESS]

Inspect geographical and network details for an IP address or your local machine.

Flags:
  -i, --ip-only    Print only the IP address (concise mode)
  -j, --json       Output raw structured JSON
  -4, --ipv4       Force IPv4 network connection (default)
  -6, --ipv6       Force IPv6 network connection
  -h, --help       Display this help message
  -V, --version    Display version information

Short flags may be combined, e.g. -ij4.

Examples:
  eyep                    # Human-readable table
  eyep -j                 # Raw JSON output for local machine
  eyep -j 8.8.8.8         # Raw JSON output for target IP
  eyep -j 8.8.8.8 | jq .  # Pretty-printed JSON
  eyep -ij4               # IP-only, JSON, forced over IPv4
`, prog)
}

type options struct {
	ipOnly  bool
	jsonOut bool
	family  string
	target  string
}

type action int

const (
	actionRun action = iota
	actionHelp
	actionVersion
	actionError
)

type parseResult struct {
	opts options
	act  action
	msg  string
}

// actionOption records the first early-exit flag (-h or -V) seen on the
// command line so it takes effect even if later arguments fail to parse.
type actionOption struct {
	act *action
	set action
}

func (o actionOption) String() string { return "false" }
func (o actionOption) Type() string   { return "bool" }

func (o actionOption) Set(value string) error {
	on, err := strconv.ParseBool(value)
	if err != nil {
		return errors.New("must be true or false")
	}
	if on && *o.act == actionRun {
		*o.act = o.set
	}
	return nil
}

// familyOption assigns the address family when its flag is used, so the last
// of -4 and -6 on the command line wins.
type familyOption struct {
	family  *string
	network string
}

func (o familyOption) String() string { return o.network }
func (o familyOption) Type() string   { return "bool" }

func (o familyOption) Set(value string) error {
	on, err := strconv.ParseBool(value)
	if err != nil {
		return errors.New("must be true or false")
	}
	if on {
		*o.family = o.network
	}
	return nil
}

// parseArgs parses POSIX/GNU-style flags with pflag, including short-flag
// clusters (e.g. -ij4) and interspersed positional arguments.
func parseArgs(args []string) parseResult {
	opts := options{family: "tcp4"}
	var act action

	fs := pflag.NewFlagSet("eyep", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}

	fs.BoolVarP(&opts.ipOnly, "ip-only", "i", false, "print only the IP address")
	fs.BoolVarP(&opts.jsonOut, "json", "j", false, "output raw structured JSON")
	fs.VarP(familyOption{&opts.family, "tcp4"}, "ipv4", "4", "force IPv4 network connection")
	fs.VarP(familyOption{&opts.family, "tcp6"}, "ipv6", "6", "force IPv6 network connection")
	fs.VarP(actionOption{&act, actionHelp}, "help", "h", "display this help message")
	fs.VarP(actionOption{&act, actionVersion}, "version", "V", "display version information")
	for _, name := range []string{"ipv4", "ipv6", "help", "version"} {
		fs.Lookup(name).NoOptDefVal = "true"
	}

	err := fs.Parse(args)

	res := parseResult{opts: opts, act: act}
	if res.act != actionRun {
		return res
	}
	if err != nil {
		res.act = actionError
		res.msg = parseErrorMessage(err)
		return res
	}
	rest := fs.Args()
	if len(rest) > 0 {
		res.opts.target = rest[0]
	}
	if len(rest) > 1 {
		res.act = actionError
		res.msg = "Unexpected argument " + rest[1]
	}
	return res
}

// parseErrorMessage translates pflag's errors to the CLI's style.
func parseErrorMessage(err error) string {
	var notExist *pflag.NotExistError
	if errors.As(err, &notExist) {
		if notExist.GetSpecifiedShortnames() != "" {
			return "Unknown flag -" + notExist.GetSpecifiedName()
		}
		return "Unknown flag --" + notExist.GetSpecifiedName()
	}
	var invalidValue *pflag.InvalidValueError
	if errors.As(err, &invalidValue) {
		return fmt.Sprintf("Invalid value %q for --%s", invalidValue.GetValue(), invalidValue.GetFlag().Name)
	}
	return err.Error()
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWith(args, stdout, stderr, func(family string) backend {
		return newHTTPBackend(family)
	})
}

// runWith is run with an injectable backend factory, used by tests.
func runWith(args []string, stdout, stderr io.Writer, newBackend func(family string) backend) int {
	prog := "eyep"
	if len(args) > 0 {
		prog = filepath.Base(args[0])
	}
	var argv []string
	if len(args) > 1 {
		argv = args[1:]
	}

	res := parseArgs(argv)
	switch res.act {
	case actionHelp:
		usage(stdout, prog)
		return 0
	case actionVersion:
		fmt.Fprintln(stdout, version)
		return 0
	case actionError:
		fmt.Fprintf(stderr, "Error: %s\n\n", res.msg)
		usage(stderr, prog)
		return 1
	}

	opts := res.opts
	if opts.target != "" && !validIP(opts.target) {
		fmt.Fprintf(stderr, "Error: Invalid IP address: %s\n", opts.target)
		return 1
	}

	api := newBackend(opts.family)
	ip := opts.target
	if ip == "" {
		body, err := api.discover()
		ip = strings.TrimRight(body, "\n")
		if err != nil || ip == "" || !validIP(ip) {
			fmt.Fprintln(stderr, "Error: Could not determine public IP address.")
			return 1
		}
	}

	if opts.ipOnly {
		if opts.jsonOut {
			fmt.Fprintf(stdout, "{\"ip\":\"%s\"}\n", ip)
		} else {
			fmt.Fprintln(stdout, ip)
		}
		return 0
	}

	body, err := api.lookup(ip)
	data := strings.TrimRight(body, "\n")
	if err != nil || data == "" {
		fmt.Fprintf(stderr, "Error: Failed to fetch data for IP %s.\n", ip)
		return 1
	}

	if opts.jsonOut {
		fmt.Fprintln(stdout, data)
		return 0
	}

	table, err := renderTable(data)
	if err != nil {
		fmt.Fprintf(stderr, "Error: Unexpected response from API for IP %s.\n", ip)
		return 1
	}
	if strings.HasPrefix(table, "Error:") {
		fmt.Fprintln(stderr, table)
		return 1
	}
	fmt.Fprintln(stdout, table)
	return 0
}
