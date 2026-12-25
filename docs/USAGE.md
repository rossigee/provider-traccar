# Usage Guide

This guide explains how to use the Traccar Crossplane provider.

## Prerequisites

- Crossplane v1.17.0 or later
- A running Traccar server instance
- Traccar API access credentials

## Installation

### Using the Package

```bash
kubectl apply -f https://raw.githubusercontent.com/rossigee/crossplane-providers/master/provider-traccar/package/crossplane.yaml
```

### Manual Installation

```bash
kubectl apply -f package/crossplane.yaml
```

## Creating Resources

### Traccar Server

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

### Traccar Device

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

### Traccar User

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

### Traccar Route

```yaml
apiVersion: provider-traccar.crossplane.io/v1alpha1
kind: TraccarRoute
metadata:
  name: main-route
spec:
  forProvider:
    name: main-route
    devices: [1, 2, 3]
    color: "#00ff00"
    active: true
    serverRef:
      name: main-server
```

## References

- [API Coverage](API-COVERAGE.md) - Complete API endpoint coverage
- [Test Coverage](TEST-COVERAGE.md) - Test coverage requirements
- [Contributing](../CONTRIBUTING.md) - How to contribute
