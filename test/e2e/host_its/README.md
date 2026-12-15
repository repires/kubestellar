# Host-type ITS end to end test

This scenario exercises KubeStellar with an external (host-type) Integration
Test Suite (ITS). In this configuration the ITS is not created as a fresh
`kind` cluster on the test runner; instead it is a pre-existing cluster that the
hosting environment provides.

The scenario is invoked with `--env host_its`:

```bash
cd test/e2e
./run-test.sh --env host_its
```

The script reuses the same bash scenario as the default `kind` environment, but
expects the following kubeconfig contexts to be pre-created:

- `its1` — the host-type ITS cluster
- `cluster1`, `cluster2` — two workload execution clusters

Use `kubectl config rename-context` if your existing clusters use other names.