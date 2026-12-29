package main

import (
	"errors"
	"net"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"
)

// listen starts a real listener on a free port of this computer.
func listen(t *testing.T) net.Listener {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { listener.Close() })
	return listener
}

// closedAddress returns an address where nothing listens any more.
func closedAddress(t *testing.T) string {
	t.Helper()
	listener := listen(t)
	listener.Close()
	return listener.Addr().String()
}

func TestIsOpen(t *testing.T) {
	listener := listen(t)
	address := listener.Addr().String()

	if !isOpen(address, defaultTimeout) {
		t.Errorf("isOpen(%q) = false while something listens", address)
	}

	// A nanosecond is too short to connect, so the timeout must win.
	if isOpen(address, time.Nanosecond) {
		t.Errorf("isOpen(%q) = true with a timeout of 1ns", address)
	}

	listener.Close()

	if isOpen(address, defaultTimeout) {
		t.Errorf("isOpen(%q) = true after the listener closed", address)
	}
}

func TestProbe(t *testing.T) {
	address := listen(t).Addr().String()
	tests := []struct {
		name    string
		address string
		timeout time.Duration
		want    string
	}{
		{"accepted", address, defaultTimeout, stateOpen},
		{"refused", closedAddress(t), defaultTimeout, stateClosed},
		{"timed out", address, time.Nanosecond, stateClosed},
		{"impossible port", "127.0.0.1:99999", defaultTimeout, stateError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got, err := probe(test.address, test.timeout); got != test.want {
				t.Errorf("probe(%q) = %q, %v; want %q", test.address, got, err, test.want)
			}
		})
	}
}

func TestClassify(t *testing.T) {
	// Made-up errors, so that the test never looks up a real name.
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"refused", syscall.ECONNREFUSED, stateClosed},
		{"timeout", os.ErrDeadlineExceeded, stateClosed},
		{"unknown host", &net.DNSError{Err: "no such host", IsNotFound: true}, stateError},
		{"lookup timeout", &net.DNSError{Err: "timeout", IsTimeout: true}, stateError},
		{"other", errors.New("something else"), stateError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// net.Dial wraps its errors like this.
			err := &net.OpError{Op: "dial", Net: "tcp", Err: test.err}
			if got := classify(err); got != test.want {
				t.Errorf("classify(%v) = %q, want %q", err, got, test.want)
			}
		})
	}
}

func TestParseArgs(t *testing.T) {
	const address = "127.0.0.1:80"
	tests := []struct {
		name    string
		args    []string
		want    options
		wantErr bool
	}{
		{"default", []string{address}, options{address: address, timeout: 2 * time.Second}, false},
		{"custom", []string{"-timeout", "500ms", address}, options{address: address, timeout: 500 * time.Millisecond}, false},
		{"policy", []string{"-policy", "rules.csv"}, options{policy: "rules.csv", timeout: 2 * time.Second}, false},
		{"policy and timeout", []string{"-timeout", "1s", "-policy", "rules.csv"}, options{policy: "rules.csv", timeout: time.Second}, false},
		{"no address", nil, options{}, true},
		{"two addresses", []string{address, address}, options{}, true},
		{"zero", []string{"-timeout", "0s", address}, options{}, true},
		{"negative", []string{"-timeout", "-1s", address}, options{}, true},
		{"no unit", []string{"-timeout", "5", address}, options{}, true},
		{"policy and address", []string{"-policy", "rules.csv", address}, options{}, true},
		{"empty policy", []string{"-policy", "", address}, options{}, true},
		{"port name", []string{"127.0.0.1:http"}, options{address: "127.0.0.1:http", timeout: 2 * time.Second}, false},
		{"no host", []string{":80"}, options{address: ":80", timeout: 2 * time.Second}, false},
		{"no port", []string{"127.0.0.1"}, options{}, true},
		{"empty port", []string{"127.0.0.1:"}, options{}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseArgs(test.args)
			if test.wantErr {
				if err == nil {
					t.Fatalf("parseArgs(%q) gave no error", test.args)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != test.want {
				t.Errorf("parseArgs(%q) = %+v, want %+v", test.args, got, test.want)
			}
		})
	}
}

func TestRunSingleAddress(t *testing.T) {
	open := listen(t).Addr().String()
	closed := closedAddress(t)
	tests := []struct{ address, want string }{
		{open, "open " + open + "\n"},
		{closed, "closed " + closed + "\n"},
	}
	for _, test := range tests {
		var stdout, stderr strings.Builder
		code := run([]string{test.address}, &stdout, &stderr)
		if code != 0 || stdout.String() != test.want || stderr.String() != "" {
			t.Errorf("run(%q) = %d, stdout %q, stderr %q; want 0, %q and no stderr",
				test.address, code, stdout.String(), stderr.String(), test.want)
		}
	}
}

// Issue #6: without a port nothing is ever checked, so the answer must be an
// error and not "closed".
func TestRunAddressWithoutPort(t *testing.T) {
	const address = "127.0.0.1"
	var stdout, stderr strings.Builder
	code := run([]string{address}, &stdout, &stderr)
	if code != 2 {
		t.Errorf("run(%q) = %d, want 2", address, code)
	}
	if strings.Contains(stdout.String(), "closed") {
		t.Errorf("run(%q) printed %q for an address it never checked", address, stdout.String())
	}
	if !strings.Contains(stderr.String(), address) {
		t.Errorf("stderr %q does not mention %q", stderr.String(), address)
	}
}
