---
title: "2026 at NeoNephos: The Year Sovereignty Got a Release Cadence"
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
summary: "The Bundeswehr, the Bundesbank and SAP showed up. The commit graph barely flinched. 18 repositories, about 10,000 merged PRs and a foundation that grew by doing the boring part well."
---
![NeoNephos 2026, Year in Review](/images/2026-review/neonephos-cover.jpg)


This is the first of three short foundation reviews of 2026, followed by OpenSSF and CNCF. The full LWCN year in review comes out on December 30. All numbers cover January 1 to December 14, 2026.

"Digital sovereignty" was the phrase of the year in European tech. It was on keynote slides, in procurement papers and in more press releases than we care to count. Most of it was talk. NeoNephos is where some of that talk turned into code, and the code looks remarkably unexcited about the attention.

## 🎖️ When the army and the central bank show up

In October, BWI, the IT provider of the German armed forces, [explained](https://neonephos.org/blog/20261016_OpenDefenseCloud_BWI) what it is building on NeoNephos: the Open Defense Cloud, one of three stacks in the Bundeswehr's private cloud. Its requirements read differently from a typical SaaS roadmap. Nodes drop out. Whole sites run air-gapped. Classified data has to be processed in the field. And the whole thing is supposed to run on open source, across several stacks, to avoid lock-in and stay interoperable with NATO.

A month later the [Deutsche Bundesbank joined](https://neonephos.org/blog/20261112_deutsche-bundesbank_new_associate_member_announcement) as an associate member. In December two smaller German firms followed: [B1 Systems](https://neonephos.org/blog/20261204_B1-systems_new_general_member_announcement) from Vohburg, upstream contributors to the kernel, KVM, QEMU and OpenStack since 2004, and [DEEDCON](https://neonephos.org/blog/20261204_deedcon_new_general_member_announcement) from Langenfeld, who run platforms for defense, energy and healthcare.

That is not a typical open source membership list. These organisations don't join foundations for the logo wall. They join because they need the software to still exist, and still be maintained, in ten years.

At Open Source Summit Europe in Prague, SAP's Tarek Becker [put the argument](https://neonephos.org/blog/20261022_open_source_summit) in one line: sovereignty has to be operational, not theoretical. It requires choice. He backed it with a survey number (94% of respondents call digital sovereignty at least somewhat important) and three projects: Gardener, Open Component Model and Platform Mesh. Those three are also the busiest repositories in our data.

## 📊 What the repositories say

The [NeoNephos project overview](https://neonephos.org/project_overview) lists 16 projects. LWCN tracked 16 repositories for 14 of them since [October 12](https://github.com/mfahlandt/lwcn/commit/0219b18b9ca8e8b27b8b070df3707ceed781393d). The two missing ones were accepted in November, Thalamus and Open Crypto Broker. For this review we backfilled one repository each (`thalamus-ai/provider-native` and `open-crypto-broker/crypto-broker-server`), so the numbers cover **all 16 projects with 18 repositories**, backfilled for the whole year.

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

## 🚀 The calm one

You would expect a foundation in the middle of a political moment to show it in the graphs. It doesn't. Of the three foundations we track, NeoNephos had the flattest curve. Merged PRs averaged 793 a month in the first half and 999 between September and November (+26%). Commits were almost identical in both halves (7,456 vs. 7,506). October was the busiest month with 1,187 merged PRs, driven by Open Component Model (309, its best month), Gardener (258) and Cortex (154).

The excitement, such as it is, sits in the newer projects:

- **Platform Mesh** merged nearly nothing until May, then started releasing in June (40 releases that month) and had its busiest month in November with 182 merged PRs.
- **Chantico** started merging PRs in May and published 63 releases this year, the first in March.
- **Thalamus** started life inside CobaltCore and [outgrew it](https://neonephos.org/blog/20261118_thalamus_new_project). It is a Kubernetes-native inference service for sovereign LLM deployments: model weights, prompts and context stay inside your perimeter. It went from 6 merged PRs a month in the first half to 44 between September and November, and became its own project in November. Sovereign AI is going to be a bigger topic in 2027, and this is one of the few places where it already ships code.
- **Open Crypto Broker** lets applications switch cryptographic algorithms through configuration instead of code changes. With post-quantum migration on every security roadmap, that is a quiet but useful building block. It merged 143 PRs over the year and was [accepted](https://neonephos.org/blog/20261118_opencryptobroker_new_project) alongside Thalamus.

Four of the 18 repositories are new since the second half of 2025: Chantico, the Katalis EWBI Operator, Thalamus and Open Crypto Broker. Together they went from 25 to 72 merged PRs a month. The 14 established repositories grew by 21%, from 768 to 927.

## 🔐 The CVE number is a Linux number

40 of 602 releases (6.6%) referenced a CVE or GHSA, 20 in each half. 34 of those 40 are Garden Linux, where nearly every release names the CVEs it fixes. That's what you'd expect from a Linux distribution, and it makes the foundation-level percentage mostly a Garden Linux number. Open Component Model had the other six.

## 🧭 Our take

Steady is underrated. For a defense IT provider or a central bank, the most attractive property of a platform is not a hockey stick. It is the release that comes out on schedule, the CVE that gets named in the release notes, the maintainer who is still there next year. Gardener shipped 135 releases in 2026, enough for the top five of all 281 repositories we track. Garden Linux named its CVEs in nearly every release. That is what "operational sovereignty" looks like in a commit log.

The open question for 2027 is breadth. Three repositories (Open Component Model, Gardener and Cortex) carried more than half of all merged PRs. New members like B1 Systems and DEEDCON are the right kind of signal. If they show up in the commit graph next year, and not only on the members page, NeoNephos will have earned the headlines it got this year.

## 📐 Notes

- We track one selected main repository per NeoNephos project. Gardener, for example, has many more repositories than `gardener/gardener`. Treat these numbers as a view of the core repos, not of the full foundation.
- Thalamus and Open Crypto Broker were backfilled for this review. Both are spread across several repositories; we picked the most active one each. Both are on the LWCN tracking list since December 17.
- LWCN follows the NeoNephos blog since week 43. Seven posts made it into the newsletter since then; all of them are linked above.
