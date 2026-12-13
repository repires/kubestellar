# KubeStellar Ecosystem

This document maps the KubeStellar sub-projects that form a coherent multi-cluster platform.

## Sub-projects

### Core

| Repository | Role | Activity Signal |
|------------|------|----------------|
| [`kubestellar/kubestellar`](https://github.com/kubestellar/kubestellar) | Core multi-cluster orchestration (BindingPolicy, WDS, ITS, WEC) | v0.30.0 (May 13) |

### User Interface

| Repository | Role | Activity Signal |
|------------|------|----------------|
| [`kubestellar/console`](https://github.com/kubestellar/console) | AI-powered multi-cluster dashboard, 350+ card types | v0.3.30-weekly, weekly releases |
| [`kubestellar/console-marketplace`](https://github.com/kubestellar/console-marketplace) | 153 community card types (dashboards, presets, themes) | Active (sec-check merges today) |

### AI Agent Tooling

| Repository | Role | Activity Signal |
|------------|------|----------------|
| [`kubestellar/console-kb`](https://github.com/kubestellar/console-kb) | AI mission knowledge base (2MB+ of community fixes, 12 categories + runbooks) | Active (Istio mission added today) |
| [`kubestellar/kubestellar-mcp`](https://github.com/kubestellar/kubestellar-mcp) | MCP server for AI agent tooling (Claude, Cursor, Windsurf) | Very active (4 merges today) |

### Infrastructure & Support

| Repository | Role | Activity Signal |
|------------|------|----------------|
| [`kubestellar/ocm-transport-plugin`](https://github.com/kubestellar/ocm-transport-plugin) | Transport plugin integration for Open Cluster Management (OCM) | — |
| [`kubestellar/kubeflex`](https://github.com/kubestellar/kubeflex) | Flexible framework for hosting control planes | — |
| [`kubestellar/infra`](https://github.com/kubestellar/infra) | Infrastructure configuration, Prow jobs, CI/CD automation | — |
| [`kubestellar/community`](https://github.com/kubestellar/community) | Community governance, meeting notes, membership | — |

## Ecosystem breadth

The KubeStellar platform spans:

- **153 marketplace card types** across 19 categories: GPU, AI/ML, ArgoCD, OPA, Trivy, Falco, cost, games
- **Kagenti AI Agent Platform integration** with 8 dedicated dashboard cards
- **LLM-d inference monitoring** with 12 specialized cards
- **Orbit operational runbooks**: backup, cert rotation, version drift, health checks
- **Console-KB** categories: cncf-generated, cncf-install, llm-d, multi-cluster, orbit, security, troubleshooting, workloads

## Using this map

This ecosystem document helps:

- **Evaluators** discover the full breadth of KubeStellar beyond core controllers
- **Contributors** understand where their skills fit (UI, AI, infrastructure, content)
- **CNCF incubation review** as evidence of multi-project community adoption

## Cross-linking

- Console docs → kubestellar core, marketplace, console-kb
- Marketplace README → kubestellar, console
- KB README → kubestellar, console
- MCP README → kubestellar core
