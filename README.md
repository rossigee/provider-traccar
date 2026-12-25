# Crossplane Provider Traccar

A Crossplane provider for managing Traccar instances and devices.

## What is Traccar?

Traccar is a free and open source multi-platform vehicle tracking platform. It supports various GPS devices and protocols, and can track vehicles, ships, aircraft, and other mobile assets.

## Resources

This provider manages the following resources:

- `TraccarServer` - Traccar server instances
- `TraccarDevice` - Traccar devices registered in the server
- `TraccarUser` - Traccar users with access to devices
- `TraccarRoute` - Routes for tracking devices

## Prerequisites

- Crossplane v1.17.0+
- Traccar server v4.0+
- Go 1.22+

## Installation

```bash
kubectl apply -f https://raw.githubusercontent.com/rossigee/provider-traccar/master/package/crossplane.yaml
```

## Usage

### Create a Traccar Server

```yaml
apiVersion: provider-traccar.crossplane.io/v1alpha1
kind: TraccarServer
metadata:
  name: main-server
spec:
  forProvider:
    name: main-server
    host: traccar.example.com
    port: 8080
    apiKey: "your-api-key"
    active: true
```

### Create a Traccar Device

```yaml
apiVersion: provider-traccar.crossplane.io/v1alpha1
kind: TraccarDevice
metadata:
  name: vehicle-001
spec:
  forProvider:
    name: vehicle-001
    deviceid: "TRK123456789"
    model: "Garmin GT20"
    active: true
    serverRef:
      name: main-server
```

### Create a Traccar User

```yaml
apiVersion: provider-traccar.crossplane.io/v1alpha1
kind: TraccarUser
metadata:
  name: admin-user
spec:
  forProvider:
    name: admin-user
    username: "admin"
    role: "admin"
    active: true
    serverRef:
      name: main-server
```

### Create a Traccar Route

```yaml
apiVersion: provider-traccar.crossplane.io/v1alpha1
kind: TraccarRoute
metadata:
  name: main-route
spec:
  forProvider:
    name: main-route
    devices:
      - 1
      - 2
      - 3
    color: "#00ff00"
    active: true
    serverRef:
      name: main-server
```

## Development

### Build

```bash
make test
make lint
make generate
```

### Run Tests

```bash
make test
```

### Coverage

```bash
make coverage
```

## API Coverage

See [docs/API-COVERAGE.md](docs/API-COVERAGE.md) for the current API coverage status.

## Test Coverage

See [docs/TEST-COVERAGE.md](docs/TEST-COVERAGE.md) for test coverage requirements.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution guidelines.

## License

Apache License 2.0
