---
title: "2026 at NeoNephos: Steady Work Under the Sovereignty Headlines"
date: 2026-12-22T09:00:00Z
lastmod: 2026-12-22T09:00:00Z
draft: false
images:
  - /images/2026-review/neonephos-cover.jpg
keywords:
  - NeoNephos
  - Gardener
  - Open Component Model
  - Garden Linux
  - Sovereign Cloud
  - Year in Review
description: "What the 16 NeoNephos projects (18 repositories) did in 2026: merged PRs, releases, security fixes and the foundation news we covered since October."
summary: "Eighteen repositories, about 10,000 merged PRs and a release rhythm that barely moved all year. Open Component Model and Gardener carried most of the work, Garden Linux carried most of the security fixes."
---

This is the first of three short foundation reviews of 2026, followed by OpenSSF and CNCF. The full LWCN year in review comes out on December 29. All numbers cover January 1 to December 14, 2026.

The [NeoNephos project overview](https://neonephos.org/project_overview) lists 16 projects. LWCN tracked 16 repositories for 14 of them since [October 12](https://github.com/mfahlandt/lwcn/commit/0219b18b9ca8e8b27b8b070df3707ceed781393d): Gardener, Garden Linux, IronCore, two CobaltCore repos (Cortex and the OpenStack Hypervisor Operator), Greenhouse, Platform Mesh, two Open Micro Frontend Platform repos, Open Resource Discovery, OpenControlPlane, Open Component Model, the Katalis EWBI Operator, Luigi, OpenKCM and Chantico.

The two projects missing from that list were the ones accepted in November: **Thalamus** and **Open Crypto Broker**. For this review we backfilled one repository for each (`thalamus-ai/provider-native` and `open-crypto-broker/crypto-broker-server`), so the numbers below cover **all 16 projects with 18 repositories**. Repository numbers are backfilled for the whole year. Blog coverage starts in week 43.

## 📊 The numbers

| | Merged PRs | Commits | Releases | Releases with CVE/GHSA |
|---|---|---|---|---|
| 18 NeoNephos repos | 10,030 | 14,962 | 602 | 40 |

![NeoNephos merged PRs and releases per month](/images/2026-review/foundation-neonephos.png)

| Repository | Merged PRs | Commits | Releases |
|---|---|---|---|
| open-component-model/open-component-model | 2,516 | 2,487 | 87 |
| gardener/gardener | 2,263 | 1,904 | 135 |
| cobaltcore-dev/cortex | 1,031 | 1,576 | 0 |
| luigi-project/luigi | 614 | 606 | 17 |
| gardenlinux/gardenlinux | 549 | 892 | 36 |
| platform-mesh/platform-mesh | 498 | 3,858 | 109 |
| openmcp-project/openmcp | 471 | 506 | 65 |
| cloudoperators/greenhouse | 426 | 432 | 18 |

Gardener is a heavyweight in any list: its 135 releases put it in the top five of all 281 tracked repositories.

## 🚀 Velocity: the calm one

Of the three foundations, NeoNephos had the flattest curve. Merged PRs averaged 793 a month in the first half and 999 between September and November (+26%). Commits were almost identical in both halves (7,456 vs. 7,506). October was the busiest month with 1,187 merged PRs, driven by Open Component Model (309, its best month), Gardener (258) and Cortex (154).

Several newer projects ramped up during the year:

- **Platform Mesh** merged nearly nothing until May, then started releasing in June (40 releases that month) and had its busiest month in November with 182 merged PRs.
- **Chantico** started merging PRs in May and published 63 releases this year, the first in March.
- **Thalamus** went from 6 merged PRs a month in the first half to 44 between September and November, ahead of its acceptance into the foundation in November. Open Crypto Broker merged 143 PRs over the year.

Four of the 18 repositories are new since the second half of 2025: Chantico, the Katalis EWBI Operator, Thalamus and Open Crypto Broker. Together they went from 25 to 72 merged PRs a month. The 14 established repositories grew by 21%, from 768 to 927.

## 🔐 Security fixes come from the OS

40 of 602 releases (6.6%) referenced a CVE or GHSA, 20 in each half. 34 of those 40 are Garden Linux, where nearly every release names the CVEs it fixes. That's what you'd expect from a Linux distribution, and it makes the foundation-level percentage mostly a Garden Linux number. Open Component Model had the other six.

## 📰 What we covered

Seven NeoNephos blog posts made it into LWCN since week 43:

- [NeoNephos & Open Defense Cloud by BWI](https://neonephos.org/blog/20261016_OpenDefenseCloud_BWI) (week 43). The German armed forces' IT provider building on the NeoNephos stack is about as concrete as "sovereign cloud" gets.
- [NNF at Open Source Summit Europe](https://neonephos.org/blog/20261022_open_source_summit) (week 45)
- Two new projects accepted in week 48: [Open Crypto Broker](https://neonephos.org/blog/20261118_opencryptobroker_new_project) and [Thalamus](https://neonephos.org/blog/20261118_thalamus_new_project)
- Three membership announcements (weeks 47 and 50)

The sovereignty theme around NeoNephos was louder in other places. In our headline analysis, "sovereignty / EU" topics peaked in Q1 at 1.6% of all linked articles, well before we followed the NeoNephos blog. It also shows up on the CNCF side, with [OVHcloud joining as a Platinum member](https://www.cncf.io/announcements/2026/10/07/cncf-welcomes-ovhcloud-a-leading-european-cloud-provider-and-global-cloud-and-ai-player-as-a-platinum-member/) in week 42.

## 📐 Notes

- We track one selected main repository per NeoNephos project. Gardener, for example, has many more repositories than `gardener/gardener`. Treat these numbers as a view of the core repos, not of the full foundation.
- Thalamus and Open Crypto Broker were backfilled for this review. Both are spread across several repositories; we picked the most active one each. Both are on the LWCN tracking list since December 17.
- Blog coverage starts with week 43, so seven posts cover about two months, not the year.
