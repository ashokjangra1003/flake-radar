# Flake Radar

Spot Go tests that pass and fail in the same set of repeated runs.

**Go 1.22+** · Standard library · Test event aggregation

## Run it

```sh
go run . < example.json
go test ./...
```

The example covers a retry that passed. To try your own data, send one JSON object to standard input.

```json
{"events":[{"package":"api","test":"TestRetry","action":"fail"},{"package":"api","test":"TestRetry","action":"pass"}]}
```

The result is written to standard output.

```json
["api::TestRetry"]
```

## How it works

Paste the Test, Package and Action fields from Go test events into the example format. Remember both pass and fail outcomes per package and test. Ignore package-level events, skips and other actions. A mixed result is a lead to investigate.

Read [the implementation](unstable.go) and [the test cases](unstable_test.go) together. The tests also cover a stable failure and an unknown package. Invalid input produces a message on standard error and a nonzero exit status.

## Try extending it

Read the raw newline-delimited stream from go test -json and group by commit.
