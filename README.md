## Overview

A simple text completion/editing/auto-correction tool, designed for handling English <u>sentences and phrases</u>.

- All the <u>properly handling</u> use cases with inputs and their correct outputs are in `assets/`
- The files in `assets/` also used for testing the program. Another, more "atomic" tests are in `internal/`

If parsing or file handling fails, you see print with error message.


## How to use

Go to the `cmd/go-reloaded`:
```sh
cd cmd/go-reloaded
```

Run with passing arguments in this way:
```sh
go run . <input_filepath> <output_filepath>
```


## Testing

Follow the commands being in root directory.

Basic tests:
```sh
go test ./internal/lexis
go test ./internal/semantics
go test ./internal/syntax
```

Much more use cases:
```sh
go test ./cmd/tests/
```