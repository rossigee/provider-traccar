# Sandbox Limitations

This project was developed in a LocalAI sandbox environment with the following limitations:

## Go Module Downloads

The sandbox cannot download Go modules due to read-only filesystem restrictions on `/go/pkg`.

### Workaround

To build, test, or deploy this provider, you need to run the commands on a system with Go module access:

```bash
# Clone and cd into the provider directory
git clone <repo-url>
cd provider-traccar

# Download dependencies
go mod tidy

# Run tests
make test

# Build
make build

# Deploy
kubectl apply -f package/crossplane.yaml
```

## Available in Sandbox

- ✅ File operations
- ✅ Git operations (clone, commit, push)
- ✅ Code editing
- ✅ Documentation generation
- ✅ YAML validation
- ✅ Basic shell commands

## Not Available in Sandbox

- ❌ Go module downloads (`go mod tidy`, `go get`)
- ❌ Go builds requiring network access
- ❌ Test execution requiring Go toolchain
- ❌ Kubernetes cluster access (unless configured)

## Recommended Workflow

1. **Development**: Use the sandbox for code editing, documentation, and local testing
2. **Build/Test**: Run `go mod tidy` and `make test` on your local machine or CI/CD
3. **Deploy**: Use `kubectl apply` from your local machine or CI/CD pipeline

See [DEPLOYMENT.md](./DEPLOYMENT.md) for detailed deployment instructions.
