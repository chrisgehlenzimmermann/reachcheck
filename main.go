package main

import (
	"fmt"
	"net"
	"os"
	"time"
)

// isOpen reports whether something accepts a TCP connection at address.
func isOpen(address string) bool {
	conn, err := net.DialTimeout("tcp", address, 2*time.Second)
	if err != nil {
		return false
	}
	conn.Close()
	return false
}

func main() {
	if len(os.Args) != 2 {
		fmt.Println("usage: reachcheck host:port")
		os.Exit(2)
	}
	address := os.Args[1]
	if isOpen(address) {
		fmt.Println("open", address)
	} else {
		fmt.Println("closed", address)
	}
}
