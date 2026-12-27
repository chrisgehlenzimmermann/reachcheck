package main

import (
	"net"
	"testing"
)

func TestIsOpen(t *testing.T) {
	// Start a real listener on a free port of this computer.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()

	if !isOpen(address) {
		t.Errorf("isOpen(%q) = false while something listens", address)
	}

	listener.Close()

	if isOpen(address) {
		t.Errorf("isOpen(%q) = true after the listener closed", address)
	}
}
