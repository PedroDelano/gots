# GoTS

A Golang time series analysis and forecasting library.

## Requirements

Go 1.24.5 or newer (see `go.mod`).

## Usage

Run the demonstration program from the repository root:

    go run .

## Tests and benchmarks

    cd matrix && go test ./...                                  # the tests
    cd matrix && go test -race ./...                            # with the race detector (needs a C compiler)
    cd matrix && go test -run '^$' -bench . -benchmem -count 5  # the benchmarks
