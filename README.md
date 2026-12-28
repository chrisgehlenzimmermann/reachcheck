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
