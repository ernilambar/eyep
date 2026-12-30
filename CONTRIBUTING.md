# Contributing

Thanks for your interest in improving `eyep`.

## Requirements

- Go 1.27 or later
- `npx` for changelog validation ([flatlog](https://github.com/ernilambar/flatlog))

## Development

```sh
git clone https://github.com/ernilambar/eyep.git
cd eyep
go build -o eyep .
go run . -h
```

## Quality gate

Run these before opening a pull request:

```sh
gofmt -l .                          # must print nothing
go vet ./...
go test ./...
npx @nilambar/flatlog@3.2.0 validate # changelog structure
```

## Conventions

- Use the standard library first; `github.com/spf13/pflag` is the only allowed
  third-party module.
- Format with `gofmt` (tabs for indentation).
- Send user-facing errors to stderr with a clear message and a non-zero exit
  code.
- Test with `httptest` and injected backends; never call the real network in
  tests. See `runWith` in `main.go` and `testBackend` in `api_test.go`.
- `VERSION` is the single source of truth for the release tag. The release
  workflow rejects a tag that disagrees with it.

## Changelog

Add user-facing changes to `CHANGELOG.md` with
[flatlog](https://github.com/ernilambar/flatlog):

```sh
npx @nilambar/flatlog@3.2.0 bullet "Added: ..."
```

Use the `Added:`, `Changed:`, and `Fixed:` prefixes. Run
`npx @nilambar/flatlog@3.2.0 release <version>` when tagging.

## License

By contributing, you agree that your contributions are licensed under the
[MIT License](LICENSE).
