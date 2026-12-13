# KubeStellar Roadmap

This document outlines the planned direction for KubeStellar core, the CNCF Sandbox multi-cluster orchestration engine. It is a living document and will be updated as priorities evolve based on community feedback, user needs, and ecosystem changes.

**Last Updated:** 2026-12-13

For the detailed, dated project plan, see the [KubeStellar GitHub Project Board](https://github.com/orgs/kubestellar/projects) and [open milestones](https://github.com/kubestellar/kubestellar/milestones). For historical context, see the legacy roadmap in the [docs repository](https://github.com/kubestellar/docs/blob/main/docs/content/kubestellar/roadmap.md).

## Completed Milestones

### v0.28–v0.29 — Kubernetes Upgrade & OCM Convergence (2025)
- Upgrade to Kubernetes 1.31 baseline and track KubeFlex/OCM releases
- OCM/ACM convergence work on the registration and status addons

### v0.30 — Hardening & Observability (2026)
- Kubernetes 1.32 tracking and dependency currency
- Transport-layer correctness fixes for wrapped-object lifecycle
- Documentation consolidation into the kubestellar/docs repository

### v0.31 — Edge Propagation Correctness (2026-12-10)
- Binding deletion now deletes all wrapped objects on the WECs
- KubeFlex 0.9.8 and ocm-status-addon 0.2.0-rc21 tracking

## Current Priorities (Near-Term, Q4 2026 – Q1 2027)

### Transport & Lifecycle Correctness
The dominant theme from recent bug reports and open PRs (#4025–#4080) is correctness of the WDS→WEC propagation path. Priorities:

- **Recreate-as-update race** (#4062 and sub-issues #4063, #4064): a delete+create on the WDS must not reach the edges as an in-place update; broken StatefulSets must be fenced on recreate.
- **Late state reconciliation** (#4068, #4069): edge drift must not let a CronJob launch a Job from a stale change, and reconciliation must be able to undo effects of running controllers.
- **Silent non-delivery** (#4070): objects of some kinds are never downsynced with no condition, event, or log. Every drop must surface a signal.
- **ResourceClaim and DRA support** (#4073): Pod `spec.resourceClaims[].resourceClaimName` must not be dropped by the work agent.
- **Manual-selector Job handling** (#4065, covered by PR #4067): preserve `spec.selector` when `manualSelector` is true.
- **Token Secret handling** (#4072, covered by PR #4074): strip WDS-issued token data from service-account-token Secrets before transport to stop the delete/recreate loop.

### Supply-Chain Security & Release Integrity
- **Signed releases** (#4083): GPG signing and SLSA provenance for published artifacts.
- **OpenSSF Best Practices scorecard** ([project 8266](https://www.bestpractices.dev/en/projects/8266)): raise the percentage/grade tracked in #4082; keep the roadmap itself public per the criterion.
- **clomonitor.io** ([cncf/kubestellar](https://clomonitor.io/projects/cncf/kubestellar)): close remaining findings.

### Contributor & Community Health
- **PR triage SLA & stage labels**: all open issues carry `stage/010-actionable` / `stage/040-covered-by-pr` / `stage/stalled`; roadmap items map to milestones so new contributors can pick meaningful work.
- **LFX mentorship alignment**: five active LFX projects (#3537, #3521, #3522, #3501, #3500) track against this roadmap; each mentorship milestone should name the roadmap section it serves.
- **Adopters program**: grow `ADOPTERS.md` with confirmed production users (see [Cornell University SDF](https://github.com/Cornell-CIDA-Dev/Software-Defined-Farm) and [Tuna OS](https://github.com/tuna-os)).

## Mid-Term (Q1–Q2 2027)

- **Host-type WDS isolation** (#3980): the hub-local node must not be downsynced to spokes; WDS authoring space stays isolated.
- **Service transformation safety** (#4005, #4006, #3978): static `clusterIP`/`nodePort` preserved on downsync; no invalid `healthCheckNodePort` output; edge drift on delivered fields reconciled.
- **PV/PVC binding correctness** (#3977): hub must not clear `claimRef.uid` absent on the WDS.
- **Declarative BindingPolicy re-evaluation** (#4016, covered): namespace label changes re-evaluate `namespaceSelectors` without manual intervention.
- **Custom JSONPath array/wildcard traversal** (#3965): `[ * ]` and array traversal support in the custom parser, if demand holds.
- **OCM/ACM convergence continuation**: keep registration/status addon parity as upstream releases land.

## Long-Term (2027+)

- **Kubernetes API currency**: stay within one minor version of the latest Kubernetes release; drop EOL baselines promptly.
- **Edge observability**: first-class status aggregation across WECs (building on the `status` fixes in #4056) so operators see per-cluster condition without polling each edge.
- **Air-gapped/offline edge operation**: full WEC operation without internet connectivity for restricted environments.
- **Upstream contribution**: push transport-generic fixes (SSA for CSIDriver #4025, mutable field sync #4044) back to the relevant upstream projects where applicable.

## Non-Goals

KubeStellar core intentionally does **not** aim to:

- **Replace kubectl or Helm** — KubeStellar orchestrates existing cluster APIs; it does not provision infrastructure or replace the standard Kubernetes tooling.
- **Be a GitOps engine** — KubeStellar is declarative multi-cluster orchestration; continuous reconciliation against a Git source is Argo CD / Flux territory (see the Console GitOps roadmap).
- **Ship a UI** — the Console sub-project owns the dashboard; core stays headless. See the [Console ROADMAP](https://github.com/kubestellar/console/blob/main/ROADMAP.md).
- **Manage non-Kubernetes workloads** — core focuses exclusively on Kubernetes clusters and their APIs.

## Contributing to This Roadmap

Priorities here are driven by the [project board](https://github.com/orgs/kubestellar/projects) and [open milestones](https://github.com/kubestellar/kubestellar/milestones). If you disagree with a priority or want to add an item, open an issue or propose a change in the weekly community meeting. New contributors: start with issues labeled `help wanted` and `stage/010-actionable`.
