# KubeStellar competitive positioning

This document answers the question engineers ask within their first 30 minutes of evaluating KubeStellar: **why KubeStellar instead of Karmada, Liqo, or Open Cluster Management (OCM)?** It also clarifies where those tools complement rather than compete.

For context, see the open issue it answers: kubestellar/kubestellar#3406 ("what is the competitive advantage of KubeStellar over Karmada?").

## KubeStellar in one paragraph

KubeStellar is a **push-based, policy-driven multi-cluster configuration propagation** tool. It ships desired state to **workload distribution sets (WDS)** — groups of managed clusters — without installing any agent on the spoke clusters. Delivery goes through the **installer transport service (ITS)** over a connection initiated from KubeStellar's edge, so spokes behind firewalls or NAT need no inbound access. Propagation is controlled by `BindingPolicy` objects that describe *what* may flow to *which* WDS and under what conditions, evaluated at **workload evaluation checkpoint (WEC)** time.

## At a glance

| | KubeStellar | Karmada | Liqo | Open Cluster Management (OCM) |
|---|---|---|---|---|
| **Primary model** | Push-based, policy-driven | Hub-and-spoke, policy + resource binding | Peer-to-peer network virtualization | Subscription/channel + ManifestWork |
| **Agent on managed clusters?** | No | Yes (karmada-agent) | Yes (liqo-agent) | Yes (klusterlet / managed cluster import) |
| **Transport** | ITS, connection from KubeStellar edge | karmada-controller pulls via apiserver | VXLAN/WireGuard peering between clusters | Managed cluster hub pulls, spokes push status |
| **Spoke reachability** | Spoke can be behind NAT/firewall | Spoke reachable from hub | Bidirectional peering required | Spoke reachable from hub |
| **Propagation control** | `BindingPolicy` + WDS | `PropagationPolicy` + `ResourceBinding` / `ClusterPropagationPolicy` | N/A (resource reflection for offloading) | PlacementRule / Placement + ManagedClusterSet |
| **Core strength** | Fine-grained policy-driven propagation to fleet clusters | Multi-cluster scheduling / failover across clusters | Transparent pod offload + burst capacity | Fleet lifecycle + governance at enterprise scale |
| **Relationship to KubeStellar** | — | Alternative (different architecture) | Complementary (different problem domain) | Complementary (KubeStellar builds on OCM concepts) |

## When to choose KubeStellar

Choose KubeStellar when you need:

- **Policy-driven propagation** to a defined set of clusters (WDS), with fine-grained control via `BindingPolicy`.
- **Spokes you cannot reach inbound** — edge sites, customer premises, clusters behind NAT — because ITS connects *from* KubeStellar.
- **No agent footprint** on managed clusters (e.g., customer clusters where you can't or won't install software).
- **Centralized, declarative control** of what configuration lands where, evaluated at WEC checkpoints.

## KubeStellar vs Karmada — philosophy differences

Both tools propagate Kubernetes resources across clusters, but the architectures differ:

- **No spoke agent.** Karmada requires `karmada-agent` running in every managed cluster. KubeStellar installs nothing on spokes; ITS reaches them from the control side.
- **Connectivity direction.** Karmada's hub typically needs to reach spokes (or spokes must be able to join the hub). KubeStellar's ITS initiates connections from KubeStellar's edge, so spokes behind NAT/firewall work without inbound ports.
- **Propagation model.** Karmada uses `PropagationPolicy` + `ResourceBinding` (and cluster-scoped `ClusterPropagationPolicy`). KubeStellar uses `BindingPolicy` tied to WDS groups, evaluated at WEC time.
- **Scope.** Karmada leans toward multi-cluster scheduling and failover (placement + override + failover). KubeStellar leans toward policy-driven configuration propagation to fleets.

**Choose Karmada** if you need built-in scheduling/failover across clusters and can run agents on all spokes. **Choose KubeStellar** if you want agentless, policy-driven propagation to clusters you cannot reach inbound.

## KubeStellar vs Liqo — different problem domains

Liqo is **not** a configuration-propagation tool in the same sense. It creates a peer-to-peer overlay network between clusters and reflects pods onto virtual nodes so workloads can burst/offload across cluster boundaries. It is about **compute capacity sharing and transparent pod scheduling**, not about propagating configuration/policy to managed fleets.

These are complementary. You can use Liqo to burst pods across clusters *and* KubeStellar to propagate the configuration/policy that governs those pods.

## KubeStellar vs OCM — complementary, not competing

KubeStellar builds on concepts from the Open Cluster Management (OCM) model (hub/managed cluster, placement, ManifestWork-style distribution) rather than replacing it. OCM is an enterprise fleet-management and governance platform with a broad surface (policies, applications, cluster lifecycle, observability). KubeStellar is a focused propagation layer: policy-driven distribution of configuration to WDS groups.

**Use them together:** OCM for fleet governance and cluster lifecycle; KubeStellar for the runtime propagation of configuration to the clusters OCM manages. They are not alternatives.

## KubeStellar vs ArgoCD — use together

ArgoCD is a **GitOps delivery** tool: it syncs Kubernetes manifests from Git into clusters via `Application`/`ApplicationSet`. KubeStellar is a **runtime propagation policy** tool: it decides what configuration flows to which WDS, when, and under what conditions, independent of GitOps.

**Common pattern:** ArgoCD delivers the base manifests to each cluster; KubeStellar overlays environment- or cluster-specific policy and configuration on top via `BindingPolicy`. GitOps for delivery, KubeStellar for runtime propagation.

## FAQ

**Is KubeStellar production-ready?**
KubeStellar is an active CNCF sandbox project (see GOVERNANCE.md). Production readiness depends on your use case; evaluate the WDS/ITS/BindingPolicy model against your fleet requirements.

**Can I migrate from Karmada?**
Conceptually yes: map `PropagationPolicy`/`ResourceBinding` to `BindingPolicy` + WDS, and remove `karmada-agent` from spokes. There is no automated migration tool; test propagation behavior in a staging fleet first.

**Am I locked in to OCM?**
No. KubeStellar is inspired by OCM concepts but is a standalone tool; it does not require an OCM hub or klusterlet.

## Related reading

- GOVERNANCE.md — project governance and CNCF status
- docs/content/direct/get-started.md — getting started with KubeStellar
- kubestellar/kubestellar#3406 — original competitive-advantage question
