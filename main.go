package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

const defaultTimeout = 2 * time.Second

// isOpen reports whether something accepts a TCP connection at address
// before timeout runs out.
func isOpen(address string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// parseArgs reads the address and the timeout from the command-line
// arguments, without the program name.
func parseArgs(args []string) (address string, timeout time.Duration, err error) {
	flags := flag.NewFlagSet("reachcheck", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // main prints the errors
	flags.DurationVar(&timeout, "timeout", defaultTimeout, "how long to wait")

	if err := flags.Parse(args); err != nil {
		return "", 0, err
	}
	if flags.NArg() != 1 {
		return "", 0, errors.New("expected exactly one host:port")
	}
	// net.DialTimeout treats 0 as "no timeout", so refuse it.
	if timeout <= 0 {
		return "", 0, errors.New("-timeout must be greater than 0")
	}
	return flags.Arg(0), timeout, nil
}

func main() {
	address, timeout, err := parseArgs(os.Args[1:])
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "reachcheck:", err)
		}
		fmt.Println("usage: reachcheck [-timeout 2s] host:port")
		os.Exit(2)
	}
	if isOpen(address, timeout) {
		fmt.Println("open", address)
	} else {
		fmt.Println("closed", address)
	}
}
