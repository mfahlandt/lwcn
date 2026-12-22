---
title: "2026 in Cloud Native: The Year the Agents Started Committing"
date: 2026-12-29T09:00:00Z
lastmod: 2026-12-29T09:00:00Z
draft: false
images:
  - /images/2026-review/review-cover.jpg
keywords:
  - Cloud Native
  - Kubernetes
  - CNCF
  - OpenSSF
  - NeoNephos
  - AI Agents
  - Security
  - Year in Review
description: "A look back at 2026 using the data behind Last Week in Cloud Native: 262,000 commits, 184,000 merged PRs, 7,877 linked articles and one compromised CA."
summary: "AI stayed a third of everything we linked. Established projects merged a third more PRs per month in the autumn after eight flat months. And outside one outlier, a bigger share of releases carried security fixes in H2."
---


![2026 in Cloud Native, Year in Review](/images/2026-review/review-cover.jpg)

## 👋 Welcome

In March, coding agents opened 17% of all pull requests on GitHub. In September it was more than 40%. For eight months the projects we track didn't notice: between 10,000 and 13,000 merged PRs a month, give or take. Then, in September, the curve stepped up and stayed up.

That step is the story of 2026 in cloud native, and most of this review is about what is behind it and what it cost.

This is our last post of 2026, so instead of only looking at last week we look at the whole year. Everything below comes from the LWCN pipeline itself: the 281 repositories we track, the 48 weekly article indexes and the 51 issues in the [feed](https://lwcn.dev/newsletter/feed.xml). For this review we also backfilled monthly commit, pull request and release counts for every tracked repository. Where the data has gaps, we say so. Where it cannot answer a question, we don't pretend it can.

We also published three shorter reviews per foundation in the last week: [NeoNephos](/newsletter/2026-review-neonephos/), [OpenSSF](/newsletter/2026-review-openssf/) and [CNCF](/newsletter/2026-review-cncf/). This one covers everything together.

Short version: AI was everywhere all year and never really grew from there. The projects we track got busier in the autumn, by about 40% in merged PRs. And security in the second half was a story about one bad certificate authority and a slowly growing share of fix releases.

## 📊 The year in numbers

From January 1 to December 14, the 281 tracked repositories produced:

- **262,372** commits on default branches
- **183,850** merged pull requests
- **7,757** published GitHub releases (pre-releases included, drafts excluded)
- **694** releases whose notes reference a CVE or GHSA ID

On the reading side, we linked **7,877** articles across 48 weekly indexes (7,681 unique URLs).

The most active repositories:

| | Merged PRs | Commits | Releases |
|---|---|---|---|
| #1 | hivecommons/hive (14,332) | hivecommons/hive (18,438) | hivecommons/hive (1,729) |
| #2 | cilium/cilium (4,893) | meshery/meshery (17,468) | caipe-io/ai-platform-engineering (152) |
| #3 | cockroachdb/cockroach (4,714) | kubernetes/kubernetes (9,540) | k3s-io/k3s (148) |
| #4 | envoyproxy/envoy (4,407) | backstage/backstage (9,045) | gardener/gardener (135) |
| #5 | keycloak/keycloak (4,071) | cozystack/cozystack (6,926) | cozystack/cozystack (129) |

One project jumps out, and it will keep jumping out: Hive. It had no commits at all until April and ended the year with 22% of all releases and 8% of all merged PRs. We show it separately wherever it changes the picture.

## 🚀 Velocity: the autumn was real

Releases are a bad velocity metric. Some projects tag every merge, others ship twice a year. Merged pull requests and commits are closer to "how much work went in", so we start there.

![Merged pull requests per month](/images/2026-review/velocity-prs.png)

| | Merged PRs per month | Commits per month |
|---|---|---|
| H1 average (Jan to Jun), all repos | 13,019 | 19,592 |
| September to November average, all repos | 21,077 | 28,745 |
| H1 average, excluding Hive | 12,761 | 19,197 |
| September to November average, excluding Hive | 18,179 | 24,987 |

Even without Hive, September to November averaged about 40% more merged PRs per month than the first half (+42%), and about 30% more commits. Excluding all 19 repositories with no commits in Q1 (Hive, agent-substrate, praxis-proxy and a few smaller or dormant ones), the PR growth is still +39%. October was the busiest month of the year with 22,770 merged PRs (19,631 without Hive), November had the most commits (32,322). December's 11,140 PRs cover only the first 14 days.

This is not one or two projects carrying the number. Of the 262 repositories that were already active in Q1, 179 merged more PRs per month in September to November than in the first half. The biggest absolute gainers were gVisor, Kubescape, Envoy, OpenShell, Kubernetes itself, Kairos and Argo CD.

![Commits per month](/images/2026-review/velocity-commits.png)

Releases tell a different story, and that is exactly why we don't lead with them:

![Published releases per month](/images/2026-review/velocity-releases.png)

The release count roughly doubled in H2 (2,994 in H1, 4,763 in H2). Take Hive out and it's flat: 2,994 vs. 3,034. Hive went from zero releases until August to 402 in September and 717 in November. The rest of the ecosystem shipped the same number of releases with 40% more merged work behind them.

Two things to keep in mind:

1. **The repo list is a December snapshot.** A few repositories had no activity at all in Q1, most visibly Hive, agent-substrate and praxis-proxy. They add to H2 by simply not being active in H1. The +39% figure above already excludes them.
2. **One project moved out.** CockroachDB merged about 900 PRs a month until May and close to none afterwards, so its main development is no longer visible in the tracked repo. That pulls H2 slightly down.

You could also see a jump in the newsletter itself, and that one is on us. From [week 43](/newsletter/2026-week-43/) on, every issue listed roughly three times as many releases as before (57 in week 42, 187 in week 43), and the number of distinct repos per issue went from 19 to 72. On October 12 we [expanded the tracking list](https://github.com/mfahlandt/lwcn/commit/0219b18b9ca8e8b27b8b070df3707ceed781393d) from 100 to 272 repositories, synced against the full CNCF landscape and added OpenSSF and NeoNephos projects and blogs. Week 43 was the first issue built on the new list. The monthly GitHub numbers above are not affected by this, because they apply today's list to the whole year.

![Releases and news items per issue](/images/2026-review/weekly-issue-volume.png)

Also noticeable: while release counts went up, the number of linked news items went down, from 160 to 200 per issue for most of the year to 118 to 148 from week 43 on. Busier projects, shorter reading list.

Big milestones on the way: external-secrets 2.0 and kubescape 4.0 ([week 7](/newsletter/2026-week-07/)), Meshery 1.0 ([week 14](/newsletter/2026-week-14/)), Spin 4.0 ([week 18](/newsletter/2026-week-18/)), Strimzi 1.0 and Vitess 24 ([week 19](/newsletter/2026-week-19/)), Podman 6.0 and Clusternet 1.0 ([week 27](/newsletter/2026-week-27/)), Kuma 3.0 ([week 43](/newsletter/2026-week-43/)), llm-d 1.0 ([week 44](/newsletter/2026-week-44/)), kagent 1.0 ([week 47](/newsletter/2026-week-47/)) and kbind 2.0 ([week 50](/newsletter/2026-week-50/)). Look at the second half of that list: llm-d and kagent going 1.0 is AI infrastructure growing up and getting stable APIs.

## 🤖 New projects, new members, and the agents behind them

The tracking list is a December snapshot, and that matters more than we first thought. Some of the repositories in it didn't exist a year ago, others only became CNCF projects during the year. Both groups grow fast for reasons that have nothing to do with the rest of the ecosystem. So we split the list two ways. First by when a repository was created on GitHub, which works for every repo, whatever foundation it belongs to. Second, for CNCF projects only, by the acceptance date in the [CNCF landscape](https://github.com/cncf/landscape). OpenSSF and NeoNephos don't publish acceptance dates in a comparable format, but most of their 2026 newcomers (BOMHort, darnit, Thalamus, Open Crypto Broker) are new repositories anyway and land in the first group. The table covers all 308 repositories: the 281 on the LWCN tracking list plus the 27 OpenSSF and NeoNephos repos we backfilled for the foundation reviews.

| Group | Repos | Merged PRs per month, H1 | September to November | Change |
|---|---|---|---|---|
| All repositories | 308 | 13,588 | 21,898 | +61% |
| Created on GitHub since July 2025 | 18 | 710 | 4,003 | +464% |
| CNCF projects accepted in 2026 | 25 | 1,805 | 5,967 | +231% |
| **Everything else, without Hive** | **274** | **11,676** | **15,722** | **+35%** |

Roughly half of the autumn growth comes from projects that are new, or new to a foundation. The established projects grew by about a third. That's still a lot, but it's not 61%. Their monthly curve is also telling: 10,000 to 13,000 merged PRs a month from January to August, then 13,825 in September, 16,649 in October and 16,691 in November. Flat for eight months, then a step.

Two caveats. Some landscape entries carry a 2026 date because a project moved, not because it is new (Velero, Tekton and nmstate are among them). And the "everything else" group still contains CockroachDB, whose development left the tracked repo in June.

### What changed in the autumn

We can't prove why the step happened, but the timing lines up with the biggest shift in how code got written this year. GitHub's [Octoverse 2026](https://blog.github.com/news-insights/octoverse/octoverse-commits-pushes-reach-new-highs-in-2026-as-developers-build-with-agents/) (October 28) reports that coding agents started 17% of pull requests on GitHub in March and more than 40% in September, 110 million in September alone. GitHub saw activity "surging around June", and since June about 55% of all commits came from brand-new repositories. New repositories with an agent configuration file logged eight times as many commits as new ones without. In the [Stack Overflow 2026 survey](https://stackoverflow.blog/2026/10/06/the-results-of-the-2026-developer-survey-are-here/), Claude Code (66%) and GitHub Copilot (59%) were the agents of choice.

Our data shows the same two things, with a delay. New repositories in our list grew by 464%, the rest by 35%, and established projects only moved from September on, about three months after GitHub's surge. That fits how mature projects work: human review, DCO sign-off and maintainer bandwidth sit between an agent's draft and a merge.

What we could measure directly from public data:

- **Agent configuration files are everywhere now.** 140 of 308 repositories (45%) have at least one: AGENTS.md in 121, CLAUDE.md in 64, `.github/copilot-instructions.md` in 30. The first ones showed up in mid 2025, and they kept coming at 3 to 13 repositories a month throughout 2026.
- **Agents mostly don't sign their work.** In a sample of 83 repositories (the 60 with the most merged PRs plus 23 random ones), PRs opened by GitHub's Copilot coding agent account were 0.4% of merges in H1 and below 0.1% in the autumn. Dependabot and Renovate together fell from 12.7% to 9.8% share, because everything else grew faster. Agent-assisted work in established projects arrives under a human account, which is what policies like Kubernetes' [AI guidance](https://kubernetes.io/blog/2026/06/26/open-source-maintainership-in-the-age-of-ai/) (June 26) require: the human contributor stays responsible for every line.
- **Disclosure is growing where projects ask for it.** We searched PR descriptions for tool mentions and AI disclosures (Claude Code, Codex, Cursor, "AI-assisted", "Assisted-by") in seven large repositories. Hive went from zero until July to 419 such PRs in November. This only shows that a PR mentions a tool, not who wrote it, and seven repositories are too few for an ecosystem number.
- **Projects are writing rules.** Dozens of tracked projects added AI sections to their contribution guides this year, from Envoy, gRPC and Keycloak, which allow AI help with human accountability, to containerd ("Pull requests must be opened by a human") and OpenBao, which asks contributors to disable AI agents entirely. The [LF Research survey](https://www.linuxfoundation.org/press/new-lf-research-survey-shows-generative-ai-cuts-open-source-coding-time-in-half-but-25-of-incoming-pull-requests-are-considered-ai-slop) in October explains why: maintainers consider 25% of incoming pull requests AI slop.

And the projects themselves changed. In September the CNCF accepted a batch of agent infrastructure into the sandbox, including [Agent Substrate and OpenShell](https://www.cncf.io/announcements/2026/11/10/) (announced November 10), along with agentregistry, AI Runway and Hive. Together, the repositories accepted in 2026 tripled their merged PRs. Part of the cloud native velocity of 2026 is the ecosystem building the platform for the agents that are, in turn, writing more of its code.

## 🔐 Security: a bigger share, once you remove the noise

Everyone expected the second half to be "the security half". The newsletter certainly mentioned more CVE and GHSA IDs per issue:

| | CVE/GHSA IDs per issue | Issues without a single ID |
|---|---|---|
| H1 | 2.62 | 7 of 26 |
| H2 | 4.04 | 3 of 25 |

Part of that is the longer release list from week 43 on: before week 43, H2 issues averaged 3.19 IDs, from week 43 on 5.56. More repos listed, more CVEs mentioned.

The headlines we linked tell a similar story. Security and supply chain titles were 2.3% of links in Q3 and 4.1% in Q4, the highest of the year, even though Q4 is only two and a half months long. One caveat again comes from our own config change: 16 of the 63 Q4 security headlines are from the OpenSSF blog, which we only started following in October. Without those it's 3.1%, still the highest quarter of the year, but less of a jump.

The release data is where Hive matters most:

![Share of releases referencing a CVE or GHSA](/images/2026-review/cve-share-monthly.png)

| | Releases | With CVE/GHSA reference | Share |
|---|---|---|---|
| H1, all repos | 2,994 | 304 | 10.2% |
| H2, all repos | 4,763 | 390 | 8.2% |
| H2, excluding Hive | 3,034 | 387 | 12.8% |

Counted naively, the share of security releases dropped in H2. But Hive's 1,729 releases contain only three CVE references, and they all land in the second half. Without Hive, 12.8% of H2 releases referenced a CVE or GHSA, up from 10.2%. October was the peak: 98 of 636 releases (15.4%).

Counted across all repositories including Hive, the share fell from 10.2% to 8.2%, so the "bigger share" in the heading is a statement about everything except Hive. So yes, there was a security shift in H2, just a quieter one than the headlines suggested: the same number of releases, but more of them carrying a fix.

The outside world points the same way. Google's threat intelligence team [reported](https://cloud.google.com/blog/topics/threat-intelligence/vulnerability-discovery-and-exploitation-trends-in-the-ai-era) on September 30 that published vulnerability disclosures doubled from 5,045 in January to 10,477 in July, and linked part of that to AI-assisted discovery. More findings upstream means more fix releases downstream. Our October peak comes a few months after that curve, but we can show the timing, not the cause.

### The eMudhra wave

The one security story that clearly belongs to the second half is the compromised eMudhra intermediate CA (CVE-2026-111943). It shows up in zero first-half issues and dominates weeks 44 to 48. From [week 44](/newsletter/2026-week-44/):

> Cilium v1.20.4 - An out-of-band security patch release that upgrades Go to 1.26.10 to distrust compromised eMudhra intermediate CA certificates (CVE-2026-111943).

Then came Crossplane, SPIRE, Trivy, cert-manager, Kube-OVN, KubeVela ("moving default images off compromised eMudhra CA chains", [week 48](/newsletter/2026-week-48/)) and still Prometheus 3.17 in [week 51](/newsletter/2026-week-51/). It is a good reminder of how much of our ecosystem shares one Go toolchain and one trust store. One CA goes bad and half the landscape cuts a patch release.

### What security work actually looked like

Most of it is not glamorous. Mentions of runtime and dependency bumps (Go versions, base images, libraries) in security-related release notes went from 153 in H1 to 270 in H2. In the first half, the long runner was CVE-2026-34986 in go-jose, which kept showing up for seven weeks between [week 16](/newsletter/2026-week-16/) and [week 26](/newsletter/2026-week-26/).

Some fixes from the second half that are worth remembering:

- **Envoy v1.36.9** ([week 27](/newsletter/2026-week-27/)) bundled fixes for an authz per-route crash, ext_proc issues and an OAuth2 code verifier padding oracle.
- **Keycloak** ([week 27](/newsletter/2026-week-27/)) fixed a group-admin escalation to realm-admin (CVE-2026-9099).
- **Crossplane** ([week 27](/newsletter/2026-week-27/)) fixed a TOCTOU in package signature verification (GHSA-mf7q-r4rv-jv94).
- **Podman v5.8.7** ([week 39](/newsletter/2026-week-39/)) closed host file overwrites through crafted layer tarballs or symlinks.
- **Capsule** ([week 44](/newsletter/2026-week-44/)) fixed an authorization bypass via namespaces/status.
- **Podman v6.2.0** ([week 47](/newsletter/2026-week-47/)) fixed a "bypass of Digest and Signature validation" (CVE-2026-111361).
- **Argo CD v3.6.6** ([week 51](/newsletter/2026-week-51/)) bumped bundled Helm to fix CVE-2026-93739 around external `$ref`s in `values.schema.json`.

Authorization and access control fixes became more common: keyword hits in release notes went from 12 to 29. That is a small number, so treat it as a hint, not a trend.

### What did *not* happen (in our data)

If you expected prompt injection and MCP to drive the H2 security conversation: not in release notes. Mentions of AI agents and sandboxing in security entries stayed flat (112 vs. 113), MCP exactly the same (54 vs. 54). "Prompt injection" appears in only six issues all year. Supply chain hardening (SLSA, cosign, SBOM, provenance, digest checks) also stayed flat at 116 vs. 123. That doesn't mean nobody worked on it. It means it became normal enough that it stopped making headlines in release notes.

## 🧭 What we read about

![Headline topics by quarter](/images/2026-review/topics-quarterly.png)

**AI held a third of everything.** Titles about AI, LLMs or agents were 31.2%, 33.6%, 30.3% and 33.9% of all linked articles from Q1 to Q4. No growth, no decline, a very high plateau. The topic didn't get bigger, it moved: from GPU utilization early on ([Reclaiming underutilized GPUs in Kubernetes](https://www.cncf.io/blog/2026/01/20/reclaiming-underutilized-gpus-in-kubernetes-using-scheduler-plugins/)) to inference platforms and agent runtimes reaching 1.0 in the autumn.

**Ingress-nginx was a Q1 event.** Gateway API and Ingress headlines went from 14 in Q1 to zero in Q4. The archival of ingress-nginx ([CNCF blog](https://www.cncf.io/blog/2026/01/27/navigating-the-ingress-nginx-archival-why-now-is-the-time-to-move-to-cilium/)) produced a burst of migration articles, then the topic was done.

**GitOps and WASM went quiet.** GitOps fell from 1.0% to 0.4% of headlines, WASM from 0.8% to 0.3%. Both are still shipping (Argo CD and Flux releases are in almost every issue), people just stopped writing think pieces about them. That is usually what maturity looks like.

**Sovereignty peaked early.** 1.6% of headlines in Q1, down to 0.8% in Q3, back to 1.1% in Q4.

**Cost and observability stayed steady.** FinOps went slightly up (1.0% to 1.3%), observability stayed around 2.3% to 2.8%.

**Where the links came from** also changed. Hacker News was our biggest source in H1 (660 links) and dropped to second in H2 (473), behind The New Stack (628 and 603). CNCF blog links went up from 137 to 167, GitHub links dropped from 567 to 386.

## 🏛️ The three foundations, in one paragraph each

**CNCF** (240 repos): monthly merged PRs up 77% from H1 to the autumn, sandbox more than doubled, and nine brand-new agent repositories went from 600 to 3,800 merged PRs a month, most of it Hive. Graduated projects grew slowest and carried the security load: more than one in five of their H2 releases referenced a CVE. [Full CNCF review](/newsletter/2026-review-cncf/).

**OpenSSF** (35 repos, 31 projects): merged PRs up by about half, CVE-referencing releases up from 15 to 27, mostly from OpenBao, Cosign and BOMHort. The security tools are part of the supply chain too. [Full OpenSSF review](/newsletter/2026-review-openssf/).

**NeoNephos** (18 repos, 16 projects): the youngest foundation, and the one where sovereignty got a release cadence. Three repositories carry 58% of its merged PRs. [Full NeoNephos review](/newsletter/2026-review-neonephos/).

## 💌 Thank you

On LinkedIn alone, more than 1,000 people subscribed to it in the first twelve months. Over the last 365 days the newsletter on LinkedIn had 11,340 article views and 44,031 impressions.

The readers are who we hoped for. The biggest groups among LinkedIn subscribers are software engineers (10%) and DevOps engineers (9%), followed by founders, platform engineers and SREs (2 to 3% each). People who run this stuff, not people who sell it.

Thanks for reading.

## 🔮 Into 2027

What the data supports for next year:

- **Velocity is the thing to watch.** Established projects merged about a third more PRs per month in the autumn than in the first half, after eight flat months. If that is the agent wave reaching mature codebases, it will hold into 2027. If it was a pre-KubeCon surge, Q1 will tell us.
- **Review is the bottleneck.** More drafts, same number of maintainers. Expect more projects to write AI policies, cap open PRs and lean on automated review in 2027.
- **Security work is dependency work.** The eMudhra wave showed that a single Go release can be the most important security event of a quarter. Watch your toolchain, not just your CVE scanner.
- **AI is no longer a topic, it's the background.** A third of everything for twelve months straight. Next year the interesting question isn't whether AI shows up but which of the new 1.0 projects people actually run in production.

See you in week 1.

## 📐 How we counted

- **Repositories:** the 283 entries in our [tracking config](https://github.com/mfahlandt/lwcn/blob/f23e789ff211540b059b0d8908c9ce52cd66c21c/config/repositories.yaml) as of December 14, minus two aliases that point to the same repository (google/ko → ko-build/ko, vmware-tanzu/velero → velero-io/velero), so 281. This is today's list applied to the whole year, not what we tracked each month.
- **Window:** January 1 to December 15 (exclusive), UTC. December 14 was still running when we collected.
- **Monthly backfill:** commits on each default branch per calendar month (GitHub GraphQL commit history), merged PRs per month via GitHub search by merge date (for seven renamed repositories, such as seebom-labs/seebom → seebom-labs/BOMHort, the search was repeated against the current name, because GitHub search does not follow renames), releases by `published_at`, pre-releases in, drafts out. CVE/GHSA references are releases whose notes contain `CVE-` or `GHSA-`; that counts releases mentioning an ID, not unique vulnerabilities or verified fixes. The backfill was run on December 14 and differs slightly from our earlier yearly totals (for example 7,757 vs. 7,747 releases) because some repositories kept shipping that evening.
- **"Already active in Q1":** repositories with at least one default-branch commit between January and March. Eleven repositories had none and are excluded from the growth comparison.
- **Articles:** weekly indexes from week 4 to week 51. Weeks 1 to 3 have no index, so Q1 is undercounted; we compare shares, not totals.
- **Topics:** keyword matching on headlines. A headline can match several topics. The matching is rough (a "Flux.2" image model counts as GitOps, for example), so topics with fewer than ~20 hits per quarter are directional only. The AI share includes non-Kubernetes Hacker News posts, so read ~33% as an upper bound for AI in a cloud-native context.
- **Newsletter text:** CVE/GHSA IDs and keywords are extracted from the full text of all 51 issues. Release notes quoted as published.
- **Scripts and raw data:** everything in this review can be regenerated from the per-repo monthly data and the scripts we used to produce it.
- **Cohorts:** repository creation dates from the GitHub API, CNCF acceptance dates from the `accepted` field in `cncf/landscape` (`landscape.yml`, December 16). Agent and bot shares: GitHub search by author (`app/copilot-swe-agent`, `app/dependabot`, `app/renovate`) for the 60 repositories with the most merged PRs plus 23 random others; agent configuration files and contribution guides checked on the default branch of all 308 repositories.
- **Known limits of the tracking list:** eight tracked repositories had no commits at all in 2026, CockroachDB's public repo went almost quiet after June, and release counts include pre-releases and rolling tags (Spin's canary, for example). Merged PRs for renamed repositories were re-queried under their current names, because GitHub search doesn't follow renames. We fixed the list itself on December 17: it now has 308 repositories, including all OpenSSF and NeoNephos projects, and 41 news feeds. Issues from 2027 on are built on that list, so expect another visible jump in week 1.
