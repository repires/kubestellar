# KubeStellar Ecosystem

KubeStellar is a platform, not a single repository. The core multi-cluster
orchestration engine is complemented by sub-projects that provide a web
console, community dashboard content, an AI knowledge base, and AI agent
tooling. This document maps the ecosystem for evaluators and new contributors
coming from the main repository.

Activity signals below were recorded at discovery time (2026-06-08) and are
expected to change as releases ship. Open each repository for its current
release and test status.

## Sub-projects

| Repository | Role | Activity signal (2026-06-08) |
|---|---|---|
| [kubestellar/kubestellar](https://github.com/kubestellar/kubestellar) | Core multi-cluster orchestration: BindingPolicy, WDS, ITS, WEC | v0.30.0 (May 13) |
| [kubestellar/console](https://github.com/kubestellar/console) | AI-powered multi-cluster dashboard | v0.3.30-weekly; weekly releases, 32/32 tests passing at discovery |
| [kubestellar/console-marketplace](https://github.com/kubestellar/console-marketplace) | Community card types: dashboards, presets, themes | 153 card types across 19 categories; active |
| [kubestellar/console-kb](https://github.com/kubestellar/console-kb) | AI mission knowledge base: community fixes and runbooks | 2 MB+ of content, 12 categories + runbooks; active |
| [kubestellar/kubestellar-mcp](https://github.com/kubestellar/kubestellar-mcp) | MCP server for AI agent tooling (Claude, Cursor, Windsurf) | Very active at discovery |

## What the ecosystem adds

None of the following is visible from the core repository alone, which is
why a single map matters for evaluation:

- **153 marketplace card types** across 19 categories (GPU, AI/ML, ArgoCD,
  OPA, Trivy, Falco, cost, games).
- **Kagenti AI Agent Platform integration** — 8 dedicated dashboard cards.
- **LLM-d inference monitoring** — 12 specialized cards.
- **Orbit operational runbooks** — backup, certificate rotation, version
  drift, health checks.
- **Console-KB categories** — cncf-generated, cncf-install, llm-d,
  multi-cluster, orbit, security, troubleshooting, workloads.

## Where to start

- **Core docs and quickstart** — [kubestellar.io](https://kubestellar.io) ·
  [Quickstart](https://docs.kubestellar.io/latest/Getting-Started/quickstart/)
- **Try the Console** — [console.kubestellar.io](https://console.kubestellar.io)
  (demo mode, no install required; monitor clusters, deploy workloads,
  manage GPU resources, troubleshoot with 1,700+ AI-powered missions)
- **Browse community cards** — [console-marketplace](https://github.com/kubestellar/console-marketplace)
- **AI agent tooling** — [kubestellar-mcp](https://github.com/kubestellar/kubestellar-mcp#installation)
  for Claude, Cursor, Windsurf, and VS Code

> **AI-native stack**: combine `kubestellar-mcp` (natural-language cluster
> ops via Claude/Cursor/Windsurf) with Console's LLM-d monitoring cards for
> end-to-end AI inference infrastructure management.

## Related repositories

Core and infrastructure repositories are listed in
[`REPOSITORIES.md`](../REPOSITORIES.md). For the complete, up-to-date list
of all repositories under the KubeStellar organization, see
[github.com/kubestellar](https://github.com/kubestellar).

## CNCF incubation evidence

The multi-repository breadth documented here — core engine, console,
marketplace, knowledge base, and MCP server developed as separate
sub-projects with distinct release cadences — is evidence of broader
community adoption than the single core repository alone suggests. This
page exists so evaluators can see that breadth from the main repository
without reconstructing it repo by repo.
