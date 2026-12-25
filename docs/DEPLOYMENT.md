# Deployment Guide

This guide explains how to deploy the Traccar Crossplane provider.

## Quick Start

```bash
# Install the provider package
kubectl apply -f https://raw.githubusercontent.com/rossigee/provider-traccar/master/package/crossplane.yaml

# Verify installation
kubectl get providers
```

## Configuration

### Provider Configuration

Create a ProviderConfig to configure the Traccar API connection:

```yaml
apiVersion: pkg.crossplane.io/v1
kind: ProviderConfig
metadata:
  name: default
  namespace: crossplane-system
spec:
  credentials:
    source: SecretStore
    secretStoreRef:
      name: traccar-credentials
      kind: SecretStore
---
apiVersion: external-secrets.io/v1beta1
kind: SecretStore
metadata:
  name: traccar-credentials
spec:
  provider: vault
  vault:
    server: 'https://vault.example.com'
    path: 'traccar'
    namespace: 'default'
```

## Upgrading

### v0.1.0 to v0.2.0

No breaking changes. Existing resources continue to work.

## Rollback

```bash
kubectl delete -f https://raw.githubusercontent.com/rossigee/provider-traccar/master/package/crossplane.yaml
```

## Monitoring

### View Provider Status

```bash
kubectl get providers
kubectl describe provider provider-traccar
```

### View Provider Logs

```bash
kubectl logs -l app=provider-traccar -n crossplane-system
```

### View Provider Events

```bash
kubectl get events -n crossplane-system --field-selector involvedObject.name=provider-traccar
```
