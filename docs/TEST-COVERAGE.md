# Test Coverage Requirements

## Minimum Coverage

- All controller functions must have unit tests
- All resource operations must have integration tests
- All API endpoints must have test coverage

## Current Test Files

### Resource Tests

- `pkg/resource/traccarserver_test.go` - Server CRUD operations
- `pkg/resource/traccardevice_test.go` - Device CRUD operations
- `pkg/resource/traccaruser_test.go` - User CRUD operations
- `pkg/resource/traccarroute_test.go` - Route CRUD operations

### Controller Tests

- `pkg/controller/controller_test.go` - Controller setup and reconciliation (to be created)

## Test Targets

- pkg/controller/controller.go - 80% coverage
- pkg/resource/traccar.go - 90% coverage
- pkg/resource/traccarserver.go - 90% coverage
- pkg/resource/traccardevice.go - 90% coverage
- pkg/resource/traccaruser.go - 90% coverage
- pkg/resource/traccarroute.go - 90% coverage

## Test Structure

```
pkg/
  controller/
    controller_test.go
  resource/
    traccar_test.go
    traccarserver_test.go
    traccardevice_test.go
    traccaruser_test.go
    traccarroute_test.go
```

## Running Tests

```bash
make test
make coverage
```

## Integration Tests

- [ ] End-to-end tests with mock Traccar API
- [ ] Real Traccar instance tests
- [ ] Error handling tests
- [ ] Concurrency tests

## Code Coverage Goals

| Component | Current | Target |
|-----------|---------|--------|
| Controller | 0% | 80% |
| Resources | 80% | 90% |
| Client | 70% | 90% |
| Overall | 70% | 85% |
