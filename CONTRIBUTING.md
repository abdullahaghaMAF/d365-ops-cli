# Contributing

## Development Setup

1. Install Go 1.22+
2. Clone the repository
3. Run `go build ./...` to verify

## Building
```bash
go build -o d365.exe .
```

## Testing
```bash
go test -v ./...
```

## Code Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Run `golangci-lint` before submitting

## Pull Requests

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests and linting
5. Submit a pull request

## Reporting Issues

Use GitHub Issues. Include CLI version (`d365 version`) and `d365 doctor` output.