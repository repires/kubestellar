# Automated Testing Policy

## Overview

This project maintains an automated testing policy to satisfy OpenSSF Best Practices requirements. The policy ensures all new contributions include appropriate automated tests and that CI enforcement is in place.

## Test Infrastructure

### Go Backend

- **Unit tests**: Run via `make test` which executes `go test ./api/... ./cmd/... ./pkg/... -coverprofile cover.out`
- **Coverage requirement**: New code must have ≥80% test coverage
- **Test files**: 23 `*_test.go` files across api/, cmd/, pkg/
- **CI enforcement**: GitHub Actions workflows in `.github/workflows/` validate all tests pass before merge

### Integration Tests

- **Controller-manager**: CRD validation, CRD handling, matching tests in `test/integration/controller-manager/`
- **ArgoCD integration**: Tests in `test/integration/argocd/`
- **Environment**: Uses envtest with kubebuilder assets (v1.26.1)

### E2E Tests

- **Ginkgo suites**: Located in `test/e2e/ginkgo/`
  - `ginkgo_suite_test.go` - main ginkgo test entry point
  - `multiple_cluster_deployment_test.go` - multi-cluster deployment tests
  - `performance/ginkgo_suite_test.go` - performance benchmarks
- **Bash tests**: `test/e2e/bash/` scenarios
- **Performance tests**: `test/e2e/performance/`
- **Run script**: `test/e2e/run-test.sh` with `--test-type` flag (bash/ginkgo/performance)
- **CI**: `.github/workflows/pr-test-e2e.yml` runs ginkgo tests with increased inotify limits

### Console (Playwright)

- Separate repository at `kubestellar/console`
- AI-powered web dashboard with 350+ card types
- GPU monitoring, AI missions
- Deployed at console.kubestellar.io
- PRs referenced in root README.md

## Requirements for New Contributions

### Mandatory Test Coverage

All new functionality and core logic changes **must** include:

1. **Go unit tests** in the appropriate `*_test.go` file
2. **Coverage**: New code paths must be exercised by tests
3. **Integration tests** for controller-runtime managed resources
4. **E2E tests** for ginkgo-suite covered scenarios (or document exclusion)

### CI Enforcement

- All CI workflows must pass before PR merge
- GitHub Actions: `make test`, ginkgo suites, linting
- Prow jobs validate test coverage thresholds
- DCO sign-off required on all commits (see `CONTRIBUTING.md` Certificate of Origin section)

### Commit Message & PR Conventions

- **Commit format**: `{Short Title}: {Problem this commit is solving} {issue number if applicable}`
- **PR title prefix**: `:test:` emoji for testing policy changes
- **DCO trailer**: `Signed-off-by: Your Name <email@example.com>` on every commit
- **Squash commits**: Uninteresting intermediate commits should be squashed

### DCO Sign-off

Contributors must agree to the Developer Certificate of Origin (DCO). See `CONTRIBUTING.md` section "Certificate of Origin" for details. Each commit must include:

```
Signed-off-by: Your Name <your.email@example.com>
```

## Policy Scope

| Area | Test Type | Requirement |
|------|-----------|-------------|
| Go backend | Unit tests | ≥80% coverage for new code |
| Go backend | Integration tests | Controller-manager CRD handling |
| E2E | Ginkgo suites | All test cells must pass in CI |
| E2E | Bash tests | Default scenario with 3 kind clusters |
| Console | Playwright | Separate repo policy |

## Local Testing

Run the full test suite locally:

```bash
make test        # Go unit tests
./test/e2e/run-test.sh --test-type ginkgo  # E2E ginkgo tests
./test/e2e/run-test.sh --test-type bash    # E2E bash tests
```

## CI Workflows

Key workflows validated on every PR:

- `.github/workflows/pr-test-integration.yml` - integration tests
- `.github/workflows/pr-test-e2e.yml` - e2e ginkgo tests
- `.github/workflows/test.yml` - unit tests via `make test`
- `.github/workflows/golangci-lint.yml` - static analysis