# KubeStellar: Positioning and Comparison Guide

This document helps engineers evaluate KubeStellar in the context of the broader multi-cluster ecosystem. It answers the most common question we hear: *"How does KubeStellar compare to [Karmada / Liqo / OCM / ArgoCD]?"*

## TL;DR

KubeStellar is a **policy-driven workload propagation engine** for Kubernetes. It answers: *"Given a desired state and a set of clusters, which objects should go where, and how should I know they arrived?"*

It is **not** a cluster provisioner, a GitOps engine, or a service mesh. It is most naturally used **alongside** those tools, not instead of them.

## Core concepts (2-minute primer)

| Concept | What it is |
|---------|-----------|
| **WDS** (Workload Description Space) | A Kubernetes API server where you define workloads and propagation policies |
| **ITS** (Internal Transport System) | The mechanism that carries objects from WDS to WECs; defaults to Open Cluster Management |
| **WEC** (Workload Execution Cluster) | A downstream cluster where workloads actually run |
| **BindingPolicy** | A KubeStellar CRD that says "propagate objects matching X to clusters matching Y" |
| **CustomTransform** | A KubeStellar CRD that modifies objects in flight before they reach a WEC |
| **StatusCollector** | Returns status from WECs back to WDS objects |

## KubeStellar vs Open Cluster Management (OCM)

**Relationship: KubeStellar builds on top of OCM — complementary, not competing.**

| | KubeStellar | OCM |
|--|-------------|-----|
| Layer | Policy + propagation logic | Transport + cluster registration |
| Objects | KubeStellar `BindingPolicy` CRD | OCM `Subscription`, `Channel`, `ManifestWork` |
| Abstraction | High-level: "send workload X to clusters matching label Y" | Low-level: `ManifestWork` per cluster |
| Status | `StatusCollector` aggregates across WECs | `ManifestWork` status per cluster |

**Recommendation:** Use KubeStellar when you need declarative, policy-driven propagation with status feedback. OCM provides the transport; KubeStellar provides the intelligence on top of it.

## KubeStellar vs Karmada

| | KubeStellar | Karmada |
|--|-------------|---------|
| Architecture | No agent required on spoke clusters (ITS is a separate API server) | Spoke requires `karmada-agent` (push mode) or API aggregation (pull mode) |
| Policy model | `BindingPolicy` — Kubernetes-native CRD on WDS | `PropagationPolicy` + `ClusterPropagationPolicy`; `ResourceBinding` is an intermediate resource |
| Transport | Pluggable (defaults to OCM); ITS decoupled from WDS | Built-in; tightly coupled to hub |
| Status | `StatusCollector` per workload; flexible aggregation rules | `ResourceBinding` status; built-in aggregation for some resource types |
| Object modification | `CustomTransform` CRD | `OverridePolicy` / `ClusterOverridePolicy` |
| CNCF status | Sandbox | Sandbox |

**Choose KubeStellar when** you want a pluggable transport layer, no agents inside spoke clusters, separate control planes (WDS and ITS are different API servers), or you already use OCM for cluster management.

**Karmada may fit better when** you need a mature, stable API surface, prefer a single-binary hub-and-spoke model, or your organization already standardizes on Karmada.

**Can you use both?** Technically yes, for different workloads, but there is no official integration. Choose one as your propagation layer.

## KubeStellar vs Liqo

| | KubeStellar | Liqo |
|--|-------------|------|
| Model | Policy-driven propagation | Peer-to-peer resource offloading via virtual nodes |
| Abstraction | BindingPolicy selects which objects go where | Virtual node abstraction; scheduler-transparent offloading |
| Network | Network-agnostic; you manage connectivity | Builds its own overlay network between peers |
| Object types | Any Kubernetes object | Pod-scheduling focus (though Liqo supports broader resource reflection) |
| Status | StatusCollector returns status to WDS | Reflected resource status on virtual node |

**Liqo and KubeStellar solve different problems.** Liqo fits transparent compute offloading without changing workload manifests. KubeStellar fits explicit, policy-driven control over which objects land on which clusters.

## KubeStellar vs ArgoCD (multi-cluster)

**Relationship: Complementary. Use ArgoCD for GitOps delivery; use KubeStellar for runtime propagation policy.**

| | KubeStellar | ArgoCD |
|--|-------------|--------|
| Model | Runtime propagation policy | GitOps delivery from git to cluster |
| Trigger | BindingPolicy (label selectors on objects + clusters) | Git commit / sync webhook |
| Target | Multiple clusters, policy-driven | `Application` targets a single cluster (ApplicationSet for multi-cluster) |
| Object modification | CustomTransform in flight | Helm values, Kustomize overlays |
| Status | StatusCollector aggregates across WECs | Application health per cluster; drift detection and optional auto-sync |

**Common pattern:** GitOps (ArgoCD) manages the WDS objects; KubeStellar propagates those objects to the right WECs at runtime.

## Feature comparison matrix

| Feature | KubeStellar | Karmada | Liqo | OCM |
|---------|------------|---------|------|-----|
| No spoke agent required | ✅ | ❌ (karmada-agent) | ❌ (liqo-agent) | ❌ (OCM agent) |
| Label-based cluster selection | ✅ | ✅ | Partial | Partial |
| Object-level propagation policy | ✅ | ✅ | ❌ | Partial |
| In-flight object transformation | ✅ (CustomTransform) | ✅ (OverridePolicy) | ❌ | ❌ |
| Status aggregation | ✅ (StatusCollector) | ✅ | ❌ | Partial |
| Pluggable transport | ✅ | ❌ | ❌ | — |
| Network overlay | ❌ | ❌ | ✅ | ❌ |
| CNCF Sandbox | ✅ | ✅ | ✅ | ✅ |

## FAQ

### "KubeStellar requires OCM — am I locked in to OCM's maturity level?"

KubeStellar's transport layer is pluggable via the ITS abstraction. Today OCM is the default ITS implementation; future alternative transports are on the roadmap. The KubeStellar policy layer (BindingPolicy, CustomTransform, StatusCollector) is independent of the transport.

### "Can I migrate from Karmada to KubeStellar?"

The concepts are similar (propagation policy, override, status) but the APIs differ. There is no automated migration tooling.

### "Is KubeStellar production-ready?"

KubeStellar is used in production for policy-driven workload propagation. See the project documentation for adopter and deployment guidance.

## Further reading

- [KubeStellar documentation](https://kubestellar.io/)
- [CNCF project page](https://www.cncf.io/projects/kubestellar/)
- Community questions: [#kubestellar-dev on CNCF Slack](https://cloud-native.slack.com/archives/C097094RZ3M/)
