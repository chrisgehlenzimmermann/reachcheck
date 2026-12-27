package main

import (
	"net"
	"testing"
	"time"
)

func TestIsOpen(t *testing.T) {
	// Start a real listener on a free port of this computer.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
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

func TestParseArgs(t *testing.T) {
	const address = "127.0.0.1:80"
	tests := []struct {
		name    string
		args    []string
		want    time.Duration
		wantErr bool
	}{
		{"default", []string{address}, 2 * time.Second, false},
		{"custom", []string{"-timeout", "500ms", address}, 500 * time.Millisecond, false},
		{"no address", nil, 0, true},
		{"two addresses", []string{address, address}, 0, true},
		{"zero", []string{"-timeout", "0s", address}, 0, true},
		{"negative", []string{"-timeout", "-1s", address}, 0, true},
		{"no unit", []string{"-timeout", "5", address}, 0, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gotAddress, got, err := parseArgs(test.args)
			if test.wantErr {
				if err == nil {
					t.Fatalf("parseArgs(%q) gave no error", test.args)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if gotAddress != address || got != test.want {
				t.Errorf("parseArgs(%q) = %q, %v; want %q, %v", test.args, gotAddress, got, address, test.want)
			}
		})
	}
}
