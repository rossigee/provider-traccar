# Contributing

Thank you for your interest in contributing to the Traccar Crossplane provider!

## Development Setup

### Prerequisites

- Go 1.22+
- Crossplane v1.17.0+
- Git

### Clone the Repository

```bash
git clone https://github.com/rossigee/crossplane-providers.git
cd crossplane-providers/provider-traccar
```

### Build

```bash
make build
```

### Run Tests

```bash
make test
```

### Code Coverage

```bash
make coverage
```

## Code Style

- Follow Go formatting standards (`go fmt`)
- Add unit tests for new functionality
- Document public APIs

## Submitting Changes

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Run tests to ensure everything passes
5. Submit a pull request

## License

This project is licensed under the Apache License 2.0.
