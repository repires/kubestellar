# Adopters

Listed below are organizations that have adopted KubeStellar in one way or another. We are delighted to welcome them to the KubeStellar community. If you are using KubeStellar in your organization, we would love to add you to the list below. You can open a pull request against this file directly.


| Organization  | Description | Maturity Level | Further Information |
| ------------- | ------------- | --- | --- |
| Cornell University | Workload orchestration for the Software-Defined Farm (SDF) System | Workload Integration | [SDF Repo](https://github.com/Cornell-CIDA-Dev/Software-Defined-Farm) |
| [Tuna OS](https://github.com/tuna-os) | Contributing idle GPU capacity to the Hive network via the KubeStellar Hive Console, backed by a self-hosted Qwen3.6-27B model on a Talos Linux K8s cluster | Compute Contribution | — |

## Adopter Growth Strategy

KubeStellar is a CNCF Sandbox project working towards incubation. CNCF incubation requires **demonstrated end-user adoption** — organizations running KubeStellar to manage their own multi-cluster Kubernetes workloads in production or staging environments.

### Adopter Categories

| Category | Description | CNCF Qualification |
|----------|-------------|-------------------|
| **End-User Organizations** | Organizations using KubeStellar to manage their own clusters/workloads | ✅ Primary criterion |
| **Ecosystem Integrations** | Projects, tools, or platforms that integrate with or deploy via KubeStellar | ⚠️ Supporting evidence |
| **Contributors & Community** | Organizations contributing code, docs, or community resources | ⚠️ Supporting evidence |

### Growth Strategy

#### 1. Identify & Engage Potential Adopters
- **Fork & star analysis**: Regularly audit GitHub forks/stars to find organizations running KubeStellar
- **Slack & mailing list**: Monitor `#kubestellar-dev` and `kubestellar-users` for production deployments
- **Conference & meetup engagement**: Track KubeCon, CNCF meetups, and local Kubernetes events for KubeStellar talks
- **Issue & PR authors**: Identify orgs filing detailed production issues or contributing fixes

#### 2. Outreach Playbook
- **Template outreach email** (in `docs/adopter-outreach-template.md`) for consistent messaging
- **Self-identification form**: Simple GitHub Discussion or Google Form for orgs to opt in
- **Adopter badge**: Provide `ADOPTER.md` badge for org websites/READMEs
- **Quarterly adopter spotlight**: Blog post or community meeting segment featuring an adopter

#### 3. Onboarding New Adopters
- **PR-based addition**: Adopters add themselves via PR to this file (low friction)
- **Verification checklist**:
  - Organization name & public URL
  - Brief description of KubeStellar use case
  - Maturity level (Evaluation / Staging / Production)
  - Optional: public architecture diagram, talk, or case study link
- **Maintainer review**: Quick sanity check; merge on `/approve`

#### 4. Retention & Expansion
- **Annual check-in**: Ping listed adopters yearly to confirm continued use / update maturity
- **Reference program**: Connect new prospects with existing adopters (opt-in)
- **Roadmap alignment**: Surface adopter pain points to project roadmap via GitHub issues

#### 5. Metrics & Reporting
- Track quarterly:
  - Total end-user adopters (CNCF-qualifying)
  - Maturity distribution (Evaluation / Staging / Production)
  - New adopters added / churned
  - Adopter-driven contributions (PRs, issues, docs)
- Report in CNCF project updates and community meetings

### Maturity Levels

| Level | Definition |
|-------|------------|
| **Evaluation** | Proof-of-concept, trial, or active assessment |
| **Staging** | Running in pre-production / staging clusters |
| **Production** | Managing live workloads in production clusters |
| **Workload Integration** | Integrating KubeStellar for specific workload orchestration |
| **Compute Contribution** | Contributing compute/resources to KubeStellar-hosted infrastructure |

### Current Status

| Metric | Value |
|--------|-------|
| End-user adopters (CNCF-qualifying) | 1 (Cornell University) |
| Ecosystem integrations | 1 (Tuna OS) |
| Target for CNCF incubation | ≥ 5 end-user orgs at Production/Staging |

---

*Strategy documented per [issue #3794](https://github.com/kubestellar/kubestellar/issues/3794). Review quarterly.*
