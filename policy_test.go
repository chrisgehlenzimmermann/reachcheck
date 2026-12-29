package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const header = "name,address,expected\n"

func TestReadPolicy(t *testing.T) {
	got, err := readPolicy(strings.NewReader(header +
		"local-web,127.0.0.1:8080,open\n" +
		"local-db,[::1]:5432,closed\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []rule{
		{"local-web", "127.0.0.1:8080", "open"},
		{"local-db", "[::1]:5432", "closed"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("readPolicy = %v, want %v", got, want)
	}
}

func TestReadPolicyRefuses(t *testing.T) {
	const good = "web,127.0.0.1:80,open\n"
	tests := []struct {
		name    string
		text    string
		wantErr string // a part of the error message
	}{
		{"empty file", "", "empty"},
		{"no header", good, "first line"},
		{"columns in another order", "address,name,expected\n" + good, "first line"},
		{"no rows", header, "no rows"},
		{"missing column", header + good + "db,127.0.0.1:81\n", "line 3"},
		{"extra column", header + good + "db,127.0.0.1:81,open,x\n", "line 3"},
		{"broken quotes", header + good + "\"db,127.0.0.1:81,open\n", "line 3"},
		{"empty name", header + good + ",127.0.0.1:81,open\n", "line 3: name"},
		{"no port", header + good + "db,127.0.0.1,open\n", "line 3: address"},
		{"no host", header + good + "db,:81,open\n", "line 3: address"},
		{"port is a word", header + good + "db,127.0.0.1:http,open\n", "line 3: port"},
		{"port 0", header + good + "db,127.0.0.1:0,open\n", "line 3: port"},
		{"port too high", header + good + "db,127.0.0.1:65536,open\n", "line 3: port"},
		{"misspelled expected", header + good + "db,127.0.0.1:81,opne\n", "line 3: expected"},
		{"uppercase expected", header + good + "db,127.0.0.1:81,Open\n", "line 3: expected"},
		{"space before expected", header + good + "db,127.0.0.1:81, open\n", "line 3: expected"},
		{"expects error", header + good + "db,127.0.0.1:81,error\n", "line 3: expected"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rules, err := readPolicy(strings.NewReader(test.text))
			if err == nil {
				t.Fatalf("no error, got rules %v", rules)
			}
			if !strings.Contains(err.Error(), test.wantErr) {
				t.Errorf("error %q does not contain %q", err, test.wantErr)
			}
		})
	}
}

func TestCheckPolicyError(t *testing.T) {
	// readPolicy refuses this port. Here it gives a connection error without
	// using the network, which must fail even when closed is expected.
	rules := []rule{{"odd", "127.0.0.1:99999", stateClosed}}
	var out strings.Builder
	if checkPolicy(&out, rules, defaultTimeout) {
		t.Error("checkPolicy = true for a connection error")
	}
	if want := "FAIL odd: expected closed, found error ("; !strings.HasPrefix(out.String(), want) {
		t.Errorf("output %q does not start with %q", out.String(), want)
	}
}

func TestRunPolicy(t *testing.T) {
	open := listen(t).Addr().String()
	closed := closedAddress(t)
	tests := []struct {
		name       string
		text       string
		wantCode   int
		wantStdout string
	}{
		{
			"all pass",
			header + "web," + open + ",open\ndb," + closed + ",closed\n",
			0,
			"PASS web: expected open, found open\nPASS db: expected closed, found closed\n" +
				"2 checked: 2 passed, 0 failed\n",
		},
		{
			"keeps checking after a failure",
			header + "db," + open + ",closed\nweb," + open + ",open\n",
			1,
			"FAIL db: expected closed, found open\nPASS web: expected open, found open\n" +
				"2 checked: 1 passed, 1 failed\n",
		},
		{
			"bad last row",
			header + "web," + open + ",open\ndb," + closed + ",opne\n",
			2,
			"",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "rules.csv")
			if err := os.WriteFile(path, []byte(test.text), 0o600); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr strings.Builder
			code := run([]string{"-policy", path}, &stdout, &stderr)
			if code != test.wantCode || stdout.String() != test.wantStdout {
				t.Errorf("run = %d, stdout %q; want %d, %q", code, stdout.String(), test.wantCode, test.wantStdout)
			}
			// Only a file that can't be used writes to stderr.
			if gotErr := stderr.String() != ""; gotErr != (test.wantCode == 2) {
				t.Errorf("exit code %d with stderr %q", code, stderr.String())
			}
		})
	}
}

func TestRunPolicyMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.csv")
	var stdout, stderr strings.Builder
	code := run([]string{"-policy", path}, &stdout, &stderr)
	if code != 2 || stdout.String() != "" || !strings.Contains(stderr.String(), path) {
		t.Errorf("run = %d, stdout %q, stderr %q; want 2, no stdout and the path in stderr",
			code, stdout.String(), stderr.String())
	}
}
