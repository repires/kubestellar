# Adopters

Listed below are organizations that have adopted KubeStellar in one way or another. We are delighted to welcome them to the KubeStellar community. If you are using KubeStellar in your organization, we would love to add you to the list below.

## Why add your organization?

Adding your organization to ADOPTERS.md helps the project in several ways:

- **CNCF credibility** — CNCF Sandbox applications expect 3–5+ production adopters with testimonials
- **Community visibility** — Other users discover peers in their industry or use case
- **Maintainer insight** — The team learns which features matter most in production
- **Recruitment signal** — Engineers evaluating KubeStellar see real-world validation

## Maturity levels

| Level | Meaning |
|-------|---------|
| `Production` | Actively serving production workloads |
| `Testing` | Running in test/staging clusters with production-like workloads |
| `Evaluation` | Active proof-of-concept or pilot phase |
| `Workload Integration` | Integrating specific workloads (AI, edge, GitOps, etc.) with KubeStellar |
| `Compute Contribution` | Contributing compute resources to the KubeStellar ecosystem |

## How to add your organization (takes < 5 minutes)

1. Fork this repository (if you haven't already)
2. Edit this file and add a row to the table below using the template:

   ```markdown
   | [Your Org](https://your-org-url) | Brief description of your use case | Maturity Level | [Link to details](https://...) |
   ```

3. Commit with a clear message: `docs: add Your Org to ADOPTERS.md`
4. Open a PR with title `📖 Add Your Org to ADOPTERS.md` — the `Fixes #3791` keyword will link it to the outreach issue
5. The PR will be reviewed and merged quickly

### Example entries

```markdown
| [Acme Corp](https://acme.example.com) | Multi-cluster GitOps for 50+ edge sites across 3 regions | Production | [Case study](https://acme.example.com/ks-case-study) |
| [EdgeTel](https://edgetel.example.com) | 5G network slicing orchestration at 200+ cell sites | Testing | [Blog post](https://edgetel.example.com/ks-5g) |
| [Research Lab](https://lab.example.edu) | HPC job scheduling across federated clusters | Evaluation | — |
| [AI Infra Team](https://ai.example.com) | Distributed LLM training workload placement | Workload Integration | [Architecture doc](https://ai.example.com/ks-llm) |
| [Tuna OS](https://github.com/tuna-os) | Contributing idle GPU capacity to Hive Console | Compute Contribution | — |
```

## Current adopters

| Organization | Description | Maturity Level | Further Information |
|--------------|-------------|----------------|-------------------|
| [Cornell University](https://github.com/Cornell-CIDA-Dev/Software-Defined-Farm) | Workload orchestration for the Software-Defined Farm (SDF) System | Workload Integration | [SDF Repo](https://github.com/Cornell-CIDA-Dev/Software-Defined-Farm) |
| [Tuna OS](https://github.com/tuna-os) | Contributing idle GPU capacity to the Hive network via the KubeStellar Hive Console, backed by a self-hosted Qwen3.6-27B model on a Talos Linux K8s cluster | Compute Contribution | — |
