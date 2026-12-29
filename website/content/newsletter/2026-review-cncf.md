---
title: "2026 at the CNCF: Agents Moved In, Graduated Projects Patched"
date: 2026-12-29T09:00:00Z
lastmod: 2026-12-29T09:00:00Z
draft: false
images:
  - /images/2026-review/cncf-cover.jpg
keywords:
  - CNCF
  - Kubernetes
  - Cloud Native
  - AI Agents
  - Year in Review
description: "What 240 tracked CNCF repositories did in 2026, by maturity level: merged PRs, releases, security fixes, graduations and the new agent projects."
summary: "Monthly merged PRs up by three quarters, driven by sandbox projects and a new wave of agent infrastructure. Graduated projects grew slower and shipped the biggest share of security fixes. 240 repositories, five graduations and one foundation that changed what it is for."
---

![CNCF 2026, Year in Review](/images/2026-review/cncf-cover.jpg)

This is the last of three short foundation reviews of 2026, after [NeoNephos](/newsletter/2026-review-neonephos/) and [OpenSSF](/newsletter/2026-review-openssf/). The full LWCN year in review comes out on December 30. All numbers come from the repositories in the [LWCN tracking config](https://github.com/mfahlandt/lwcn/blob/f23e789ff211540b059b0d8908c9ce52cd66c21c/config/repositories.yaml) as of December 14 and cover January 1 to December 14, 2026.

At KubeCon in Salt Lake City on November 10, the CNCF [announced](https://www.cncf.io/announcements/2026/11/10/cncf-hits-major-milestones-with-global-community-growth-record-industry-investment-and-a-new-generation-of-projects-to-build-ai-systems-in-production/) 231 projects, 32 of them new in the past year. The headline projects were not schedulers or service meshes. They were OpenShell, a secure runtime for AI agents that NVIDIA contributed, and Agent Substrate. The same day, the KubeRay team [donated their operator](https://www.cncf.io/blog/2026/11/10/donating-kuberay-to-cncf/) to complete what they call the PARK stack: PyTorch, AI models, Ray and Kubernetes, all under the Linux Foundation.

Ten years ago the CNCF was the home of the container orchestrator. In 2026 it became the place where companies put the infrastructure for agents. Our data shows that shift, and it shows who paid for it.

## 🧩 What we counted

For the CNCF that means **240 repositories**: 41 graduated, 38 incubating and 161 sandbox projects. We track one main repository per project, so this is a view of the projects' core repos, not of every repository in every CNCF org.

## 📊 The numbers

| | Repos | Merged PRs | Commits | Releases | Releases with CVE/GHSA |
|---|---|---|---|---|---|
| Graduated | 41 | 44,969 | 55,847 | 1,248 | 229 |
| Incubating | 38 | 27,702 | 50,562 | 750 | 121 |
| Sandbox | 161 | 88,593 | 124,514 | 4,884 | 240 |
| **CNCF total** | **240** | **161,264** | **230,923** | **6,882** | **590** |

![CNCF merged PRs and releases per month](/images/2026-review/foundation-cncf.png)

The most merged PRs came from Hive (14,332), Cilium (4,893), Envoy (4,407), Keycloak (4,071), Kubernetes (3,938), gVisor (3,690), Meshery (3,360) and Argo CD (3,322).

## 🚀 Everyone got busier, sandbox the most

| | H1 avg merged PRs / month | Sep to Nov avg | Change |
|---|---|---|---|
| Graduated | 3,407 | 4,809 | +41% |
| Incubating | 2,020 | 3,023 | +50% |
| Sandbox | 5,424 | 11,387 | +110% |
| Sandbox, excluding Hive | 5,166 | 8,489 | +64% |

Every maturity level got busier in the autumn. Sandbox more than doubled, and even without Hive it grew by about two thirds. A few sandbox projects did a lot of the lifting: gVisor went from around 100 to 200 commits a month in H1 to 1,174 in October, Kubescape from about 30 commits a month in early Q1 to 847 commits in November. The biggest single month in incubating belongs to Meshery: 3,950 commits in November, more than in any other month of its year and shortly after it [became an incubating project](https://www.cncf.io/blog/2026/10/07/meshery-becomes-a-cncf-incubating-project/).

## 🤖 The agent wave in numbers

The agent story is visible in our data, not only in the press releases. Nine of the 240 repositories were created on GitHub in the second half of 2025 or later, most of them agent infrastructure (Agent Substrate, agentregistry, AI Runway, OpenShell, Praxis, MatrixHub, OpenRL, VM API and Hive). They went from 603 merged PRs a month in H1 to 3,793 in the autumn. Another 16 repositories carry a 2026 acceptance date in the CNCF landscape, among them gVisor (127 to 721 merged PRs a month), Apicurio, llm-d and OpenEverest. Some of those dates mark a move rather than a new project, Velero and Tekton for example.

| | Repos | H1 avg merged PRs / month | Sep to Nov avg | Change |
|---|---|---|---|---|
| All CNCF | 240 | 10,852 | 19,218 | +77% |
| Created since July 2025 | 9 | 603 | 3,793 | +529% |
| Accepted in 2026 (older repos) | 16 | 1,202 | 2,174 | +81% |
| Established, without Hive | 215 | 9,047 | 13,251 | +46% |

Nine new repositories went from about 600 to almost 3,800 merged PRs a month, roughly a fifth of all CNCF merge activity in the autumn. Be careful with that number: Hive alone accounts for about 2,900 of those 3,800. The other eight new repos together reached about 900 merged PRs a month. Still a lot for projects most readers had not heard of a year ago, but not a fifth of the foundation.

The CNCF blog followed the same curve. In the autumn we linked posts on [agent harnesses](https://www.cncf.io/blog/2026/09/28/the-case-for-a-cloud-native-agent-harness/), on [not giving agents root](https://www.cncf.io/blog/2026/10/08/dont-give-ai-agents-root-make-them-propose-the-next-system-state/), on [the boundary problem in agentic AI](https://www.cncf.io/blog/2026/10/29/the-boundary-problem-in-agentic-ai-is-a-platform-problem/), on [running OpenShell on Kubernetes](https://www.cncf.io/blog/2026/11/11/openshell-on-kubernetes-a-guide-for-platform-engineers/) and on [tracing multi-stage agent workflows with OpenTelemetry](https://www.cncf.io/blog/2026/12/11/how-to-trace-multi-stage-ai-agent-workflows-with-opentelemetry/). The questions are old platform questions with a new tenant: isolation, policy, identity and observability.

But the established CNCF projects still grew by almost half, more than the ecosystem average. The agent wave came on top. It did not replace the rest.

## 🔐 Graduated projects carried the security load

| | H1 releases with CVE/GHSA | Share | H2 releases with CVE/GHSA | Share |
|---|---|---|---|---|
| Graduated | 95 of 647 | 14.7% | 134 of 601 | 22.3% |
| Incubating | 68 of 399 | 17.0% | 53 of 351 | 15.1% |
| Sandbox | 86 of 1,529 | 5.6% | 154 of 3,355 | 4.6% |
| Sandbox, excluding Hive | | | 151 of 1,626 | 9.3% |

The clearest shift of the year is in graduated projects: in H2, more than one in five of their releases referenced a CVE or GHSA, up from one in seven. Graduated projects shipped slightly fewer releases in H2 than in H1 (601 vs. 647), but more of them were security releases. Envoy (30), containerd (27), Argo CD (24), Dapr (19), Prometheus and KubeVirt (14 each) led the count. Many of those H2 fixes were the Go 1.26.10 bumps after the compromised eMudhra CA (CVE-2026-111943), which we cover in the main review.

Sandbox projects have the lowest share, which is what you would expect: fewer users, fewer reports, more feature releases. Without Hive the sandbox share actually rose from 5.6% to 9.3%.

One maintainer post from December shows what that work looks like in practice. CRI-O [ended support for container-level restore](https://www.cncf.io/blog/2026/12/04/cri-o-ended-support-for-container-level-restore/), because the existing path cannot enforce that checkpoint data comes from a trusted source. It is not a CVE. It is a maintainer team deciding that a feature it cannot secure should not exist, and writing down why. That is the kind of decision graduated projects make, and the kind sandbox projects have not had to make yet.

## 🛠️ Who ran it

The numbers above are maintainer work. The more interesting stories of the year came from the people running it, and almost all of them were about AI infrastructure on plain, boring CNCF building blocks:

- **China Merchants Bank** [won the CNCF end user case study contest](https://www.cncf.io/announcements/2026/09/07/china-merchants-bank-wins-cncf-end-user-case-study-contest-for-unifying-ai-training-and-inference-on-kubernetes/) in September. One Kubernetes control plane with Kueue, KEDA, Prometheus, HAMi and Fluid now runs training, fine-tuning and inference on almost 10,000 accelerator cards. Average utilization went from 35% to more than 60%, and the cost per million tokens dropped by more than 60%.
- **Meta** [won the same contest](https://www.cncf.io/announcements/2026/11/11/meta-wins-cncf-end-user-case-study-contest-for-accelerating-ai-infrastructure-deployments-from-hours-to-minutes/) in November with a GitOps platform on Argo CD and Kargo for about 100 clusters that serve AI research and inference. Routine deployments went from more than four hours to minutes. Terraform stays for the infrastructure.
- **Adyen** [joined as a Platinum end user](https://www.cncf.io/announcements/2026/11/11/cncf-welcomes-adyen-as-platinum-end-user-member-to-advance-open-source-financial-infrastructure/), with more than 100 clusters on Cilium, Prometheus and OpenTelemetry, and open sourced kubectl-rexec for auditable `kubectl exec` in regulated environments.
- An unnamed engineering organization [moved its 2,500-VM test lab](https://www.cncf.io/blog/2026/12/03/rebuilding-2500-vm-test-lab-on-kubevirt/) from about ten vSphere clusters to KubeVirt, with Metal3 still provisioning over IPMI as before. The tests didn't notice. That is the whole point.

None of these is about the new agent projects. They are about Argo CD, KubeVirt, Prometheus and Cilium, the graduated layer from the security section. The agents get the keynotes, the graduated projects get the production workloads.

## 🎓 Moves we covered

Graduations: [Dragonfly](https://www.cncf.io/announcements/2026/01/14/cloud-native-computing-foundation-announces-dragonflys-graduation/) (week 4), [OpenTelemetry](https://www.cncf.io/announcements/2026/05/21/cloud-native-computing-foundation-announces-opentelemetrys-graduation-solidifying-status-as-the-de-facto-observability-standard/) (week 22), [Cloud Native Buildpacks](https://www.cncf.io/announcements/2026/08/11/cncf-announces-graduation-of-cloud-native-buildpacks-advancing-the-standard-for-container-builds/) (week 34), [Kubeflow](https://www.cncf.io/announcements/2026/08/17/cncf-announces-kubeflows-graduation-solidifying-the-standard-for-cloud-native-ai-operations/) (week 35) and [Karmada](https://www.cncf.io/announcements/2026/09/07/cloud-native-computing-foundation-announces-karmada-graduation/) (week 38).

New incubating projects: [Metal3](https://www.cncf.io/blog/2026/03/23/metal3-at-kubecon-cloudnativecon-europe-2026-meet-the-cncfs-freshly-incubated-bare-metal-project/) (week 13), [Microcks](https://www.cncf.io/blog/2026/05/07/microcks-becomes-a-cncf-incubating-project/) (week 20), [HAMi](https://www.cncf.io/blog/2026/07/15/hami-becomes-a-cncf-incubating-project/) (week 30), [Confidential Containers](https://www.cncf.io/blog/2026/07/22/confidential-containers-becomes-a-cncf-incubating-project/) (week 31), [K8gb](https://www.cncf.io/announcements/2026/08/05/k8gb-becomes-a-cncf-incubating-project/) (week 33) and [Meshery](https://www.cncf.io/blog/2026/10/07/meshery-becomes-a-cncf-incubating-project/) (week 42).

New in the foundation: [Higress](https://www.cncf.io/blog/2026/03/25/higress-joins-cncf-delivering-an-enterprise-grade-ai-gateway-and-a-seamless-path-from-nginx-ingress/) (week 14) and [CoHDI](https://www.cncf.io/blog/2026/07/28/welcome-cohdi-to-the-cncf-evolving-kubernetes-into-composable-disaggregated-infrastructures/) (week 32). And one goodbye: the [ingress-nginx archival](https://www.cncf.io/blog/2026/01/27/navigating-the-ingress-nginx-archival-why-now-is-the-time-to-move-to-cilium/) in week 6 kicked off the migration wave that dominated Gateway API coverage in Q1.

Eight new Platinum members: Adyen, Broadcom, CoreWeave, CVS, HAProxy, NVIDIA, OVHcloud and Vultr. Chipmakers, neoclouds and end users. We linked [OVHcloud](https://www.cncf.io/announcements/2026/10/07/cncf-welcomes-ovhcloud-a-leading-european-cloud-provider-and-global-cloud-and-ai-player-as-a-platinum-member/) (week 42), [CoreWeave](https://www.cncf.io/announcements/2026/11/10/cncf-welcomes-coreweave-as-a-platinum-member-to-further-open-source-ai-infrastructure/) and [Adyen](https://www.cncf.io/announcements/2026/11/11/cncf-welcomes-adyen-as-platinum-end-user-member-to-advance-open-source-financial-infrastructure/) (week 47).

In total we linked **304** articles from cncf.io this year, spread over every month.

## 🧭 Our take

The CNCF got a lot busier in 2026, and most of the growth came from two places: sandbox projects and agent infrastructure. Graduated projects grew slower, shipped fewer releases in the second half and put more of them into security fixes. And they are what banks, Meta and test labs actually run.

That is the split to watch in 2027. New agent projects get the keynote slots and the momentum. The graduated projects that every one of those agents runs on get the CVEs, the Go toolchain bumps and decisions like CRI-O's. If the foundation wants agents in production, it has to fund the boring layer underneath as seriously as the new one on top.

## 📐 Notes

- Maturity level is the `cncf_status` in our config as of December. Projects that graduated or moved up during the year are counted at their current level for the whole year.
- Hive (hivecommons/hive) is a sandbox project that started in April and accounts for 1,729 of the 4,884 sandbox releases, so we show sandbox numbers with and without it.
- Graduations and new projects listed here are the ones we linked in LWCN, not a complete TOC record.
