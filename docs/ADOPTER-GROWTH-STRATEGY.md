# Adopter Growth Strategy

Plan for growing [ADOPTERS.md](../ADOPTERS.md) from its current two entries to a
representative list of KubeStellar end-user organizations, for CNCF sandbox
project health. Implements [#3794](https://github.com/kubestellar/kubestellar/issues/3794).

## Who counts as an adopter

An adopter is an end-user organization that has adopted KubeStellar in some way
— running the Kubernetes scheduler, the Console, or contributing compute — and
is willing to be named publicly. Maturity levels (Evaluating, Workload
Integration, Production) are defined in [ADOPTERS.md](../ADOPTERS.md#maturity-levels).

## Outreach steps

### 1. Console adopter list

Add an `ADOPTERS.md` to [kubestellar/console](https://github.com/kubestellar/console)
mirroring this repository's format, so Console users have the same
self-declaration path. Coordinate the tier wording with that file once it exists.

### 2. CNCF Slack announcement

Post in the CNCF Slack workspace announcing the adopter list and inviting
end-user organizations to self-declare, linking the self-declaration steps in
[ADOPTERS.md](../ADOPTERS.md#add-your-organization).

### 3. Persistent call-to-action

Add a persistent "Using KubeStellar? Add your organization" call-to-action to
the [kubestellar.io](https://kubestellar.io) homepage and the hosted Console
demo, linking to the self-declaration steps in
[ADOPTERS.md](../ADOPTERS.md#add-your-organization). This is a website change
in the docs site repository, not this one.

### 4. Forklist outreach

Review the GitHub fork list of this repository for end-user organizations that
forked to deploy rather than to contribute upstream. Contact each, invite a
self-declaration row, and record the outcome.

### 5. LFX participant follow-up

Review past LFX (Linux Foundation) mentorship participants working on
KubeStellar and invite their organizations to self-declare.

## Outcome measures

Targets for the next two quarters after this plan lands:

| Measure | Target |
| --- | --- |
| Listed adopter organizations | 10 total, across all maturity levels |
| Organizations at Workload Integration or Production | at least 3 |
| Console `ADOPTERS.md` live | yes, mirroring this format |

Progress is reviewed when the ADOPTERS.md table changes; update the counts
here in the same pull request that adds adopters.
