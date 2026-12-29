package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// rule is one row of a policy file.
type rule struct {
	name     string
	address  string
	expected string // stateOpen or stateClosed
}

var policyHeader = []string{"name", "address", "expected"}

// loadPolicy opens the policy file at path and reads its rules.
func loadPolicy(path string) ([]rule, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err // the error already names the file
	}
	defer file.Close()

	rules, err := readPolicy(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rules, nil
}

// readPolicy reads and validates a whole policy. It returns either all the
// rules or an error, never only the good rows.
func readPolicy(r io.Reader) ([]rule, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = len(policyHeader)

	header, err := reader.Read()
	if err == io.EOF {
		return nil, errors.New("the file is empty")
	}
	if err != nil {
		return nil, err
	}
	if !slices.Equal(header, policyHeader) {
		return nil, fmt.Errorf("the first line must be %q, got %q",
			strings.Join(policyHeader, ","), strings.Join(header, ","))
	}

	var rules []rule
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err // the error already names the line
		}
		newRule := rule{name: row[0], address: row[1], expected: row[2]}
		if err := newRule.validate(); err != nil {
			line, _ := reader.FieldPos(0)
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		rules = append(rules, newRule)
	}
	if len(rules) == 0 {
		return nil, errors.New("the file has no rows to check")
	}
	return rules, nil
}

// validate returns an error if one of the values can't be used.
func (r rule) validate() error {
	if strings.TrimSpace(r.name) == "" {
		return errors.New("name is empty")
	}
	host, port, err := net.SplitHostPort(r.address)
	if err != nil || host == "" {
		return fmt.Errorf("address must be host:port, got %q", r.address)
	}
	// 16 bits hold the numbers from 0 to 65535.
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return fmt.Errorf("port must be a number from 1 to 65535, got %q", port)
	}
	if r.expected != stateOpen && r.expected != stateClosed {
		return fmt.Errorf("expected must be %q or %q, got %q", stateOpen, stateClosed, r.expected)
	}
	return nil
}

// checkPolicy checks every rule, writes one PASS or FAIL line for each and a
// last line with the totals, and reports whether all of them passed.
func checkPolicy(w io.Writer, rules []rule, timeout time.Duration) bool {
	failed := 0
	for _, r := range rules {
		found, err := probe(r.address, timeout)
		result := "PASS"
		if found != r.expected {
			result = "FAIL"
			failed++
		}
		fmt.Fprintf(w, "%s %s: expected %s, found %s", result, r.name, r.expected, found)
		if found == stateError {
			fmt.Fprintf(w, " (%v)", err)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "%d checked: %d passed, %d failed\n", len(rules), len(rules)-failed, failed)
	return failed == 0
}
