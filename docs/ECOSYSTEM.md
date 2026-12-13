# KubeStellar Ecosystem

KubeStellar is a platform, not a single component. The core multi-cluster
orchestration engine in this repository is complemented by sister projects in
the [kubestellar](https://github.com/kubestellar) organization that provide
the user interface, community content, and AI agent tooling. This document
maps those projects and where to start with each one. For a short summary,
see the [Ecosystem section](../README.md#ecosystem) of the root README.

## Sub-projects

| Repository | Role | Start here |
|------------|------|------------|
| [kubestellar/kubestellar](https://github.com/kubestellar/kubestellar) | Core engine — BindingPolicies, workload distribution (WDS/ITS/WEC), multi-cluster workload propagation | [Documentation](https://kubestellar.io) · [Quickstart](https://docs.kubestellar.io/latest/Getting-Started/quickstart/) |
| [kubestellar/console](https://github.com/kubestellar/console) | AI-powered web dashboard — 350+ card types, GPU monitoring, AI missions | [console.kubestellar.io](https://console.kubestellar.io) (demo mode, no install required) |
| [kubestellar/console-marketplace](https://github.com/kubestellar/console-marketplace) | Community marketplace — card presets, dashboards, and themes covering GPU/AI/ML, ArgoCD, OPA, Falco, and LLM-d | [Browse the marketplace](https://github.com/kubestellar/console-marketplace) |
| [kubestellar/console-kb](https://github.com/kubestellar/console-kb) | AI knowledge base — community missions and operational runbooks for the Console AI features to draw on | [Browse the knowledge base](https://github.com/kubestellar/console-kb) |
| [kubestellar/kubestellar-mcp](https://github.com/kubestellar/kubestellar-mcp) | MCP server — natural-language multi-cluster operations for AI agents in Claude, Cursor, Windsurf, and VS Code | [Installation instructions](https://github.com/kubestellar/kubestellar-mcp#installation) |

## How the pieces fit together

- **Core** ([kubestellar](https://github.com/kubestellar/kubestellar)):
  BindingPolicies declare which workloads go to which clusters; the core
  controllers propagate and reconcile them.
- **Console** ([console](https://github.com/kubestellar/console)): the
  graphical surface for the platform — monitor clusters, deploy workloads,
  manage GPU resources, and troubleshoot, with AI-assisted missions.
- **Marketplace** ([console-marketplace](https://github.com/kubestellar/console-marketplace)):
  extends the Console with community-contributed dashboards, card presets,
  and themes.
- **Knowledge base** ([console-kb](https://github.com/kubestellar/console-kb)):
  supplies the shared operational knowledge (missions and runbooks) behind
  the Console's AI features.
- **MCP server** ([kubestellar-mcp](https://github.com/kubestellar/kubestellar-mcp)):
  gives AI agents tool-level access to the same multi-cluster operations
  from an editor or chat client.

A common starting combination is the AI-native stack: Console for
visualization and AI missions, plus `kubestellar-mcp` for
natural-language cluster operations — for example, [LLM-d](https://github.com/kubestellar/console-marketplace)
inference monitoring cards in the Console, driven by an AI agent connected
through the MCP server.

## Finding more projects

The five projects above are the ones that form the user-facing platform.
Other repositories under the [kubestellar organization](https://github.com/kubestellar)
cover transports, hosting, infrastructure, and community governance.
