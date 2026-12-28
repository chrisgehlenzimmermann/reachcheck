package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"syscall"
	"time"
)

const defaultTimeout = 2 * time.Second

const usage = `usage: reachcheck [-timeout 2s] host:port
       reachcheck [-timeout 2s] -policy rules.csv`

// The states that probe can find.
const (
	stateOpen   = "open"
	stateClosed = "closed"
	stateError  = "error"
)

// probe tries to connect to address and returns the state it found.
// When the state is not open, err says why.
func probe(address string, timeout time.Duration) (state string, err error) {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return classify(err), err
	}
	conn.Close()
	return stateOpen, nil
}

// classify decides whether a failed connection means that the address is
// closed, or that something else went wrong.
func classify(err error) string {
	// Check this first: looking up a host name can also time out, and that
	// says nothing about the port.
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return stateError
	}
	var netErr net.Error
	timedOut := errors.As(err, &netErr) && netErr.Timeout()
	if timedOut || errors.Is(err, syscall.ECONNREFUSED) {
		return stateClosed
	}
	return stateError
}

// isOpen reports whether something accepts a TCP connection at address
// before timeout runs out.
func isOpen(address string, timeout time.Duration) bool {
	state, _ := probe(address, timeout)
	return state == stateOpen
}

// options holds what the user asked for on the command line.
// Either address or policy is set, never both.
type options struct {
	address string
	policy  string // path of the policy file
	timeout time.Duration
}

// parseArgs reads the options from the command-line arguments, without the
// program name.
func parseArgs(args []string) (options, error) {
	var opts options
	flags := flag.NewFlagSet("reachcheck", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // run prints the errors
	flags.DurationVar(&opts.timeout, "timeout", defaultTimeout, "how long to wait")
	flags.Func("policy", "CSV file with the expected results", func(path string) error {
		if path == "" {
			return errors.New("the file name is empty")
		}
		opts.policy = path
		return nil
	})

	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	// net.DialTimeout treats 0 as "no timeout", so refuse it.
	if opts.timeout <= 0 {
		return options{}, errors.New("-timeout must be greater than 0")
	}
	if opts.policy != "" {
		if flags.NArg() != 0 {
			return options{}, errors.New("use either -policy or host:port, not both")
		}
		return opts, nil
	}
	if flags.NArg() != 1 {
		return options{}, errors.New("expected exactly one host:port")
	}
	opts.address = flags.Arg(0)
	// Without a port nothing can be checked, so don't call it closed.
	if _, port, err := net.SplitHostPort(opts.address); err != nil || port == "" {
		return options{}, fmt.Errorf("address must be host:port, got %q", opts.address)
	}
	return opts, nil
}

// run does the work of the program and returns its exit code.
func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stderr, "reachcheck:", err)
		}
		fmt.Fprintln(stdout, usage)
		return 2
	}

	if opts.policy != "" {
		rules, err := loadPolicy(opts.policy)
		if err != nil {
			fmt.Fprintln(stderr, "reachcheck:", err)
			return 2
		}
		if !checkPolicy(stdout, rules, opts.timeout) {
			return 1
		}
		return 0
	}

	if isOpen(opts.address, opts.timeout) {
		fmt.Fprintln(stdout, "open", opts.address)
	} else {
		fmt.Fprintln(stdout, "closed", opts.address)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
