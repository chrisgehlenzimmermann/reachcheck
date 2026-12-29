# reachcheck2
Checks whether something accepts connections at an address.

## Usage

```
go run . 127.0.0.1:8080
```

It prints `open 127.0.0.1:8080` or `closed 127.0.0.1:8080`.

It waits up to 2 seconds for an answer. Use `-timeout` to change that:

```
go run . -timeout 500ms 127.0.0.1:8080
```

Put the flag before the address, and give the time a unit, such as `500ms`, `5s` or `1m`.

## Check many addresses

Write what you expect in a CSV file. This repository has an example, `policy.csv`:

```
name,address,expected
local-web,127.0.0.1:8080,open
local-db,127.0.0.1:5432,closed
```

Build the program and give it the file:

```
go build -o reachcheck .
./reachcheck -policy policy.csv
```

It prints one line for each row and a last line with the totals. The results depend on what is running on your computer, for example:

```
PASS local-web: expected open, found open
FAIL local-db: expected closed, found open
2 checked: 1 passed, 1 failed
```

`closed` means that the connection was refused or timed out. Any other problem, such as an unknown host name, is a FAIL. `-timeout` applies to each row.

The exit code tells scripts and CI what happened:

- `0`: every row passed.
- `1`: at least one row failed.
- `2`: the arguments are wrong, or the file can't be read or has a wrong value. No address is checked.

Build the program first when you need the exit code: `go run` turns every failure into `1`.
