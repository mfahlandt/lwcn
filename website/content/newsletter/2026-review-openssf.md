---
title: "2026 at OpenSSF: More Code, More Fixes, Same Maintainers"
date: 2026-12-23T09:00:00Z
lastmod: 2026-12-23T09:00:00Z
draft: false
images:
  - /images/2026-review/openssf-cover.jpg
keywords:
  - OpenSSF
  - Supply Chain Security
  - Sigstore
  - SLSA
  - OpenBao
  - EU CRA
  - Year in Review
description: "What all 31 OpenSSF projects did in 2026, by lifecycle stage: merged PRs, releases, security fixes, and the stories behind them."
summary: "Merged PRs up by half, CVE fix releases nearly doubled, and a survey saying a quarter of incoming PRs are AI slop. 35 repositories, 31 projects and the question nobody has staffed yet: who maintains all of this?"
---

![OpenSSF 2026, Year in Review](/images/2026-review/openssf-cover.jpg)

This is the second of three short foundation reviews of 2026, after [NeoNephos](/newsletter/2026-review-neonephos/) and before CNCF. The full LWCN year in review comes out on December 30. All numbers cover January 1 to December 14, 2026.

On October 21, PHP shipped fixes for two critical vulnerabilities that could let unauthenticated attackers run code on servers. PHP runs roughly 70% of the websites whose server-side language is known. The OpenSSF [response](https://openssf.org/blog/2026/11/03/the-php-security-wake-up-call-fixes-are-only-the-beginning/) was blunt: a coordinated security release is a milestone, not the finish line. The vulnerability stays a risk on every server that doesn't update.

That sentence sums up the OpenSSF year better than any of our charts. The tooling got better, the fixes got faster, and the hard part moved to the people who have to keep up with all of it.

## 🧩 What we counted

LWCN tracked ten OpenSSF repositories this year. That is not the foundation. For this review we went through the [OpenSSF TAC project list](https://github.com/ossf/tac#projects), 31 projects with their lifecycle stage, and backfilled one main repository for every project we were missing. Sigstore gets three repos (Cosign, Rekor, Fulcio) and Scorecard two (the tool and the GitHub Action). Allstar is tracked too, but it's not on the TAC project list, so it only counts in the totals. That gives **35 repositories**:

| Stage | Projects | Repos |
|---|---|---|
| Graduated | Best Practices Badge, Sigstore, SLSA | 5 |
| Incubating | GUAC, gittuf, OpenSSF Scorecard, Repository Service for TUF | 5 |
| Sandbox | AMPEL, bomctl, BOMHort, CVE Binary Tool, darnit, Gemara, Malicious Packages, Minder, Model Signing, OpenBao, OpenVEX, Ortelius, OSPS Baseline, OSS-CRS, Privateer, Protobom, SBOMit, Secure Agentic Framework, Security Insights, Zarf | 20 |
| Stage TBD | Criticality Score, Fuzz Introspector, OSV Schema, Package Analysis | 4 |
| Not on the TAC list | Allstar | 1 |

All of them are on the LWCN tracking list since December 17.

## 📊 Where the work happened

| | Repos | Merged PRs | Commits | Releases | Releases with CVE/GHSA |
|---|---|---|---|---|---|
| Graduated | 5 | 1,457 | 1,760 | 177 | 13 |
| Incubating | 5 | 1,136 | 1,661 | 15 | 2 |
| Sandbox | 20 | 6,859 | 16,344 | 283 | 25 |
| Stage TBD | 4 | 207 | 207 | 9 | 0 |
| **OpenSSF total** (incl. Allstar) | **35** | **9,777** | **20,143** | **486** | **42** |

![OpenSSF merged PRs per month by lifecycle stage](/images/2026-review/foundation-openssf.png)

Sandbox is where the work happens: 70% of all merged PRs. The most active repositories:

| Repository | Stage | Merged PRs | Commits | Releases |
|---|---|---|---|---|
| openbao/openbao | Sandbox | 1,549 | 1,336 | 19 |
| mindersec/minder | Sandbox | 969 | 973 | 8 |
| zarf-dev/zarf | Sandbox | 696 | 696 | 51 |
| ossf/malicious-packages | Sandbox | 623 | 8,150 | 0 |
| ossf/cve-bin-tool | Sandbox | 578 | 640 | 0 |
| darnitdevorg/darnit | Sandbox | 527 | 717 | 2 |
| ossf/best-practices-badge | Graduated | 463 | 779 | 141 |
| gittuf/gittuf | Incubating | 439 | 909 | 8 |
| guacsec/guac | Incubating | 430 | 430 | 1 |
| seebom-labs/BOMHort | Sandbox | 396 | 621 | 22 |

Two of these need a word of context. Malicious Packages is a database: 8,150 commits but only 623 merged PRs, because most of its commits are data updates to malware reports. The Best Practices Badge publishes a release for nearly every deployment (141 this year), which makes it the release leader without being the busiest project.

## 🚀 Half again as busy

| | H1 avg merged PRs / month | Sep to Nov avg | Change |
|---|---|---|---|
| Graduated | 106 | 157 | +48% |
| Incubating | 90 | 127 | +42% |
| Sandbox | 485 | 750 | +55% |
| **OpenSSF total** | **708** | **1,066** | **+51%** |

November was the busiest month with 1,256 merged PRs. The growth is spread out, but a few projects stand out:

- **Malicious Packages** went from 29 merged PRs a month in H1 to 95 between September and November.
- **Minder** doubled, from 57 to 118 a month.
- **BOMHort** went from 17 to 64 a month after joining the OpenSSF Sandbox in late August.
- **Scorecard** went from 10 to 35 a month, after a quiet early summer with almost no commits.
- **Rekor** and **Fulcio** both more than doubled.

Not everything grew. OSS-CRS dropped from 28 to 8 merged PRs a month after a busy first half, and two projects were dormant all year: bomctl had no commits in 2026 (the last one is from September 2025), Criticality Score had one.

Five of the 35 repositories were created in the second half of 2025 or later: BOMHort, darnit, OSS-CRS, SBOMit and the Secure Agentic Framework. Without them, OpenSSF merged PRs grew from 626 to 929 a month (+48%). The growth is not a side effect of new projects. The established ones got busier too.

Full disclosure: LWCN is written by BOMHort's maintainer. We counted it like every other repo.



## 🔐 Security releases from the security tools

42 of 486 releases (8.6%) referenced a CVE or GHSA: 15 of 220 in the first half (6.8%) and 27 of 266 in the second (10.2%). Most came from OpenBao (16), Cosign (9) and BOMHort (5). That is the uncomfortable part of this space: the tools that secure the supply chain are part of the supply chain. A secrets manager needs its own security releases, and so does a signing tool.

The sample is small, but it moves the same way as the wider ecosystem, where we saw the CVE share of releases rise through the autumn.

## 🤖 The AI question, from both sides

The OpenSSF blog spent a lot of the autumn on AI, and the two sides of the story don't fit together neatly yet.

On one side, AI as a security tool: a [guide](https://openssf.org/blog/2026/10/20/new-openssf-guide-finding-and-fixing-vulnerabilities-using-ai/) and a [free course](https://openssf.org/blog/2026/11/24/just-launched-finding-and-fixing-vulnerabilities-using-ai-lfd126/) on finding and fixing vulnerabilities with AI, and [Privateer](https://openssf.org/blog/2026/10/13/introducing-privateer-ai-assisted-security-compliance-evaluation-framework-joins-the-openssf-sandbox/) joining the sandbox as an AI-assisted compliance framework.

On the other side, AI as a workload. An LF Research survey found that generative AI [cuts coding time by up to half, but maintainers estimate 25% of incoming PRs are AI slop](https://openssf.org/press-release/2026/10/30/new-lf-research-survey-shows-generative-ai-cuts-open-source-coding-time-in-half-but-25-of-incoming-pull-requests-are-considered-ai-slop/). A second report, [summarised by ActiveState's Abby Kearns](https://openssf.org/blog/2026/11/09/the-ai-security-gap-hiding-in-routine-maintenance/), found the biggest gap not in exotic attacks but in routine upkeep: 83% of practitioners worry about the maintenance load from a high volume of updates, 44% feel prepared for it. 60% said AI coding tools have increased the number of external dependencies in their code.

Put that next to our velocity table. Merged PRs up by half, CVE fix releases up from 15 to 27, more dependencies per project. The code is growing faster than the number of people who review it.

## 🛠️ What made it practical

The more encouraging stories of the year were about adoption, not announcements:

- **Sylva**, the telco cloud project, [wrote up its path](https://openssf.org/blog/2026/11/06/from-sigstore-to-cra-readiness-sylvas-journey-with-openssf/) from Sigstore signing and SLSA to Scorecard, the Best Practices Badge and CRA readiness, including what is still hard: most upstream dependencies are not signed or attested, so "verify your dependencies' provenance" is easier to write than to do.
- **Kubescape** [completed all six Security Slam badges](https://openssf.org/blog/2026/11/05/case-study-kubescape-completes-all-six-security-slam-badges-with-openssf/) and **CloudNativePG** [adopted the OSPS Baseline, Security Insights and Gemara](https://openssf.org/blog/2026/12/10/case-study-cloudnativepg-strengthens-security-with-osps-baseline-and-gemara/). Two CNCF projects as OpenSSF case studies: the foundations overlap more than their org charts suggest.
- **SLSA** [retired](https://openssf.org/blog/2026/12/09/the-next-chapter-what-comes-after-slsa-github-generator-and-slsa-verifier/) slsa-github-generator and slsa-verifier, the tools that made SLSA "something you can run rather than something you can read". Nothing breaks today, but if you use them, there is a migration on your 2027 list.
- **Zarf** [reached 1.0](https://openssf.org/blog/2026/11/09/announcing-zarf-1-0-security-and-stability-for-airgap-software-delivery/), with stronger package signing for airgapped delivery. Same theme as NeoNephos: disconnected environments are no longer a niche.

And the EU Cyber Resilience Act was everywhere, from [upstream contribution as CRA strategy](https://openssf.org/blog/2026/10/23/new-openssf-tech-talk-how-upstream-contribution-minimizes-technical-debt-streamlines-cra-reporting/) to a [Korean-language CRA practitioner's guide](https://openssf.org/blog/2026/12/07/from-seoul-launching-k-ossc-and-a-korean-language-practitioners-guide-to-the-eu-cra/) and a new [Japan working group](https://openssf.org/blog/2026/11/24/establishing-the-openssf-japan-working-group-connecting-japan-with-the-global-community-%e5%92%8c%e8%a8%b3%e6%97%a5%e6%9c%ac%e3%81%a8%e3%82%b0%e3%83%ad%e3%83%bc%e3%83%90%e3%83%ab%e3%82%92%e3%81%a4/). The CRA is a European law, but by the end of 2026 it was a global maintainer topic.

## 🧭 Our take

OpenSSF had a good year by every number we can measure. More projects, more merged PRs, more security releases, and real adoption stories instead of slideware.

The number we can't measure is the one that matters most for 2027: maintainer capacity. Every trend in this review adds work for the same small groups of people. More dependencies from AI tools, more PRs to triage, a quarter of them low quality, more CVEs to ship fixes for, and a regulation that turns all of it into documentation. The PHP lesson applies upstream too. A release is not the finish line, and neither is a merged PR.

## 📐 Notes

- Projects and stages come from the project table in the [OpenSSF TAC README](https://github.com/ossf/tac#projects) as of December 16, 2026. The table lists 26 projects plus OSPS Baseline (listed under SIGs) and four projects with stage TBD. We count each project at its current stage for the whole year.
- One main repository per project, except Sigstore (Cosign, Rekor, Fulcio) and Scorecard (tool and action). Multi-repo projects like Sigstore, OpenVEX or SLSA have more activity than shown. For Model Signing we use `sigstore/model-transparency`, which the TAC list links to.
- BOMHort was renamed from SeeBOM during the year. GitHub search does not follow renames, so we re-queried its merged PRs under the new name. The same fix applies to the Best Practices Badge, which moved from `coreinfrastructure` to `ossf`.
- in-toto also appears in OpenSSF material, but it is a CNCF graduated project and counts in the CNCF review.
- Small numbers: with 486 releases, the CVE share is descriptive, not a trend.

- We follow the OpenSSF blog since [October 12](https://github.com/mfahlandt/lwcn/commit/0219b18b9ca8e8b27b8b070df3707ceed781393d): 27 links (20 blog posts, 3 podcasts, 2 newsletters, 2 press releases) from week 43 to week 51.
