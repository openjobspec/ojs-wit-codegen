# Contributing to ojs-wit-codegen

`ojs-wit-codegen` is a deliberately narrow OJS Labs generator, not a general
WIT toolchain. Keep unsupported grammar explicit and preserve generated-byte
behavior unless an experimental contract change is intentional.

Use Go 1.24 or newer. Add parser and golden tests for executable changes. Run:

```bash
GOWORK=off GOFLAGS=-mod=readonly go test ./... -race
GOWORK=off GOFLAGS=-mod=readonly go vet ./...
GOWORK=off GOFLAGS=-mod=readonly go test ./... -run Golden -count=1
```

Use the private process in [SECURITY.md](SECURITY.md) for vulnerabilities.
Contributions are licensed under Apache-2.0.
