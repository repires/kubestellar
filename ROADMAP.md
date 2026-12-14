# KubeStellar Roadmap

This document outlines the planned direction for KubeStellar — the CNCF Sandbox multi-cluster orchestration engine. It is a living document that will be updated as priorities evolve based on community feedback, user needs, and ecosystem changes.

## Completed Milestones

### v0.28–v0.29 — Kubernetes Upgrade & OCM Convergence (2025)
- Upgrade to Kubernetes 1.31 baseline track
- KubeFlex/OCM releases
- OCM/ACM convergence work on registration status addons

### v0.30 — Hardening & Observability (2026)
- Kubernetes 1.32 tracking dependency currency
- Transport-layer correctness fixes
- Wrapped-object lifecycle
- Documentation consolidation into kubestellar/docs repository

### v0.31 — Edge Propagation Correctness (2026-12-10)
- Binding deletion now deletes all wrapped objects on WECs
- KubeFlex 0.9.8 and ocm-status-addon 0.2.0-rc21 tracking

## Current Priorities (Near-Term, Q4 2026 – Q1 2027)

### Transport & Lifecycle Correctness
*dominant theme: recent bug reports, open PRs (#4025–#4080)*
correctness: WDS→WEC propagation path. Priorities:
- **Recreate-as-update race** (#4062 sub-issues #4063, #4064): delete+create on WDS must not reach edges in-place; update; broken StatefulSets must be fenced on recreate.
- **Late state reconciliation** (#4068, #4069): edge drift must not let CronJob launch a percentage/grade tracked in #4082; keep roadmap itself public per criterion.
- **clomonitor.io**: close remaining findings.

### Contributor & Community Health
- **PR triage SLA & stage labels**: all open issues carry `stage/010-actionable` / `stage/040-covered-by-pr` / `stage/stalled`; roadmap items map milestones so new contributors can pick meaningful work.
- **LFX mentorship alignment**: five active LFX projects (#3537, #3521, #3522, #3501, #3500) track against this roadmap; each mentorship milestone should name roadmap section it serves.
- **Adopters program**: grow `ADOPTERS.md` confirmed production users (see Cornell University SDF and Tuna OS).

## Mid-Term (Q1–Q2 2027)
- **Host-type WDS isolation** (#3980): hub-local node must not be downsynced; spokes; WDS authoring space stays isolated.
- **Service transformation safety** (#4005, #4006, #3978): static `clusterIP`/`nodePort` preserved on downsync; no invalid `healthCheckNodePort` output; edge drift on delivered fields reconciled.
- **PV/PVC binding correctness** (#3977): hub must not clear `claimRef.uid` absent on WDS.
- **Declarative BindingPolicy re-evaluation** (#4016, covered): namespace label changes re-evaluate `namespaceSelectors` without manual intervention.
- **Custom JSONPath array/wildcard traversal** (#3965): `[ * ]` array traversal support in custom parser, demand holds.
- **OCM/ACM convergence continuation**: keep registration/status addon parity upstream releases land.

## Long-Term (2027+)
- **Kubernetes API currency**: stay within one minor version latest Kubernetes stays headless.
- **Manage non-Kubernetes workloads** — core focuses exclusively on Kubernetes clusters and their APIs.

## Contributing
Roadmap priorities driven by [project board](https://github.com/orgs/kubestellar/projects) and [open milestones](https://github.com/kubestellar/kubestellar/milestones). If you disagree priority want add item, open an issue propose change in weekly community meeting. New contributors: start issues labeled `help wanted` `stage/010-actionable`.