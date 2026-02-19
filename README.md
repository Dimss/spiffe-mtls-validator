# SPIFFE mTLS Validator

A demonstration project showcasing mutual TLS (mTLS) authentication using SPIFFE/SPIRE workload identities. This project consists of a server and client application that communicate securely using SPIFFE-based X.509 SVIDs.

## Overview

This project demonstrates how to implement zero-trust security using SPIFFE (Secure Production Identity Framework For Everyone) for workload identity and authentication. It includes:

- **Server**: An HTTPS server that validates client certificates using SPIFFE trust bundles
- **Client**: A client application that continuously makes authenticated requests to the server

Both applications fetch their identities from a SPIRE Workload API and establish mTLS connections without requiring traditional certificate management.

## Features

- Automatic workload identity provisioning via SPIRE Workload API
- mTLS authentication using X.509-SVID certificates
- JWT-SVID token fetching for additional authentication flows
- Trust domain validation and federation support
- Kubernetes-native deployment with ClusterSPIFFEID

## Prerequisites

- Go 1.25.5 or later
- SPIRE Server and Agent deployed and running
- Access to SPIRE Workload API socket (default: `unix:///run/secrets/workload-spiffe-uds/socket`)
- (Optional) Kubernetes cluster with SPIRE controller manager for production deployment

## Building

### Local Build

```bash
make build
```

This will build both the server and client binaries in the current directory.

### Docker Image

```bash
make image
```

This builds a multi-architecture Docker image for both `linux/arm64` and `linux/amd64` platforms.

## Running

### Server

The server listens for HTTPS connections and validates client certificates using SPIFFE trust bundles.

```bash
./server [OPTIONS]
```

**Options:**
- `-socket-path`: Path to SPIRE Workload API socket (default: `unix:///run/secrets/workload-spiffe-uds/socket`)
- `-allowed-domain-prefix`: Allowed trust domain prefix for client validation (default: `cluster-b`)
- `-listen-addr`: Server listen address (default: `0.0.0.0:8443`)

**Example:**
```bash
./server -socket-path unix:///run/spire/sockets/agent.sock -allowed-domain-prefix cluster-b -listen-addr 0.0.0.0:8443
```

### Client

The client continuously makes HTTPS requests to the server using mTLS authentication.

```bash
./client [OPTIONS]
```

**Options:**
- `-socket-path`: Path to SPIRE Workload API socket (default: `unix:///run/secrets/workload-spiffe-uds/socket`)
- `-srv-addr`: Server address to connect to (default: `https://localhost:8443`)

**Example:**
```bash
./client -socket-path unix:///run/spire/sockets/agent.sock -srv-addr https://server.example.com:8443
```

## How It Works

### Server Workflow

1. Fetches X.509-SVID and JWT-SVID from SPIRE Workload API
2. Creates an X.509 source for automatic certificate rotation
3. Configures TLS server with mTLS authentication
4. Validates client certificates against allowed trust domains
5. Serves HTTPS requests on the configured address

### Client Workflow

1. Fetches X.509-SVID and JWT-SVID from SPIRE Workload API
2. Creates an X.509 source for automatic certificate rotation
3. Configures HTTP client with mTLS authentication
4. Makes continuous requests to the server every second
5. Automatically retries on errors

## Kubernetes Deployment

The project includes a `ClusterSPIFFEID` resource for Kubernetes deployment with SPIRE:

```yaml
apiVersion: spire.spiffe.io/v1alpha1
kind: ClusterSPIFFEID
metadata:
  name: spiffe-http-tool-server
spec:
  className: spire-server-spire
  fallback: true
  federatesWith:
    - cluster-b
  podSelector:
    matchLabels:
      app: "spiffe-http-tool"
  spiffeIDTemplate: spiffe://{{ .TrustDomain }}/ns/{{ .PodMeta.Namespace }}/sa/{{ .PodSpec.ServiceAccountName }}
```

This configuration:
- Assigns SPIFFE IDs to pods labeled `app: spiffe-http-tool`
- Enables federation with `cluster-b` trust domain
- Uses service account-based SPIFFE ID templates

## Development

The project includes DevSpace configuration for Kubernetes-based development:

```bash
devspace dev
```

This enables:
- Live code synchronization to running pods
- Remote debugging on port 2345
- SSH access to development containers

## Security Considerations

- The server currently uses `tlsconfig.AuthorizeAny()` for client validation (line 74 in cmd/server/main.go). For production, consider using `tlsconfig.AuthorizeMemberOf()` with specific trust domain validation
- Both applications automatically rotate certificates through the SPIRE Workload API
- mTLS ensures both client and server authenticate each other

## Dependencies

- [go-spiffe/v2](https://github.com/spiffe/go-spiffe): SPIFFE Workload API client library
- SPIRE Server and Agent for workload identity provisioning

## License

This project is provided as-is for demonstration purposes.
