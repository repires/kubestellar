# KubeStellar Ecosystem

The KubeStellar ecosystem consists of five core sub-projects that work together to provide a comprehensive platform for multi-cluster Kubernetes management. This document maps each sub-project to its role, key features, and links.

## Core Sub-projects

### kubestellar (core engine)
- **Role**: Core orchestration engine providing BindingPolicy, WDS, ITS, and WEC workload propagation
- **Key Features**: Multi-cluster configuration management, policy-based deployment, seamless cluster integration
- **Links**: [Docs](https://kubestellar.io) · [Quickstart](https://docs.kubestellar.io/latest/Getting-Started/quickstart/)

### console
- **Role**: AI-powered web dashboard for multi-cluster management
- **Key Features**: 350+ card types, GPU monitoring, AI missions, real-time cluster visualization
- **Links**: [Console Dashboard](https://console.kubestellar.io) | [GitHub](https://github.com/kubestellar/console)

### console-marketplace
- **Role**: Community card presets and themes marketplace
- **Key Features**: 153 community card types across 19 categories (GPU/AI/ML, ArgoCD, OPA, Falco, LLM-d, etc.)
- **Links**: [Browse Cards](https://github.com/kubestellar/console-marketplace) | [Demo](https://console.kubestellar.io)

### console-kb
- **Role**: AI knowledge base for operational runbooks and community missions
- **Key Features**: 2MB+ of community fixes, 12 categories + runbooks, AI-powered search
- **Links**: [Browse KB](https://github.com/kubestellar/console-kb) | [AI Missions](https://console.kubestellar.io/missions)

### kubestellar-mcp
- **Role**: MCP server for AI agent tooling
- **Key Features**: Natural language cluster operations via Claude/Cursor/Windsurf/VS Code, API-based agent integration
- **Links**: [Installation Guide](https://github.com/kubestellar/kubestellar-mcp#installation) | [GitHub](https://github.com/kubestellar/kubestellar-mcp)

## Ecosystem Relationships

The sub-projects form a cohesive ecosystem:
- **console** provides the UI layer that connects to **kubestellar** core
- **console-marketplace** extends **console** with community content
- **console-kb** provides AI-powered knowledge to enhance **console** and **kubestellar-mcp**
- **kubestellar-mcp** enables natural language interaction with all components through AI agents

## Try the Ecosystem

[Try the Console →](https://console.kubestellar.io) — start in demo mode, no install required. Monitor clusters, deploy workloads, manage GPU resources, and troubleshoot with 1,700+ AI-powered missions.

> **AI-native stack**: combine [`kubestellar-mcp`](https://github.com/kubestellar/kubestellar-mcp) (natural-language cluster ops via Claude/Cursor/Windsurf) with Console's LLM-d monitoring cards for end-to-end AI inference infrastructure management.