# Plan: awesome-humans/kubernetes

This plan sets up `awesome-humans/kubernetes`: opinionated best practices for Kubernetes, made the same way as [`dotnet`](https://github.com/awesome-humans/dotnet) and [`rust`](https://github.com/awesome-humans/rust), and published as the `/kubernetes/` section of [awesome-humans.net](https://awesome-humans.net/). It follows the stages in [New ecosystems](https://github.com/awesome-humans/website/blob/main/pages/conventions/new-ecosystems.md), and says only what's particular to Kubernetes. The research behind it is in [website#272](https://github.com/awesome-humans/website/issues/272).

Written 2026-12-27. Delete this file in the pull request that resolves the last topic.

## Decisions

- **Audience:** people deploying apps, and people running clusters. Each opinion says which it's for.
- **Admission:** two years of sustained writing, as in every ecosystem.
- **Target:** the latest stable minor version, 1.38 when this was written.
- **Checks:** written in Go, with the same recipes and exit codes as `dotnet` and `rust`. Go has no opinions here. [agents/checks.md](agents/checks.md#scripts) names the style guides the checks follow.
- **Tool choices:** where no citable source picks a tool, compare two, or three at most. Each pro and con is a fact, linked to the tool's own documentation. Kubernetes tests this format before another ecosystem uses it.
- **Templates:** plain manifests with Kustomize in the first version, and no Helm chart. The Configuration opinion still covers Helm.
- **Safety:** the skills never change a cluster or read Secrets. A read-only `review-cluster` skill waits for the cluster topics.
- **Maintenance skills:** copied from an existing ecosystem, with `website`'s `just skills-drift` covering the copy.
- **When to stop:** the trial stops if fewer than four of the six app topics become opinions. If only the cluster topics stall, the app half ships alone.

## Topics

These sources in [AWESOME-HUMANS.md](AWESOME-HUMANS.md) are expected to support each topic. `kubernetes-docs` supports every one except GitOps, and has little on CI.

| Topic                  | For      | Sources                                              |
| ---------------------- | -------- | ---------------------------------------------------- |
| Security               | Apps     | `rory-mccune`, `learnkube`                           |
| Workloads              | Apps     | `learnkube`, `kostis-kapelonis`                      |
| Resources              | Apps     | `kubernetes-blog`, `learnkube`                       |
| Networking             | Apps     | `john-howard`, `rory-mccune`, `learnkube`            |
| Configuration          | Apps     | `brian-grant`, `john-howard`, `kostis-kapelonis`     |
| CI                     | Apps     | `kostis-kapelonis`, `brian-grant`, `learnkube`       |
| Upgrades               | Clusters | `robert-wimmer`, `denis-germain`                     |
| Admission policy       | Clusters | `denis-germain`, `learnkube`, `rory-mccune`          |
| Access and tenancy     | Clusters | `rory-mccune`, `learnkube`                           |
| Backup                 | Clusters | `linux-notes`                                        |
| GitOps                 | Clusters | `kostis-kapelonis`, and a comparison for the tool    |
| Network plugins        | Clusters | A comparison, with `denis-germain` and `rory-mccune` |
| External secret stores | Clusters | A comparison, with `rory-mccune`                     |

Two topics have weak support:

- **CI:** the one comparison of validation tools is from 2020, so the choice of tool needs a new comparison.
- **Backup:** it rests on `linux-notes` and the documentation, and nothing covers Velero in depth.

Add another candidate only when it fills a gap or replaces one.

## Phases

1. **Scaffold.** The prose checks, the agent instructions, and this plan: done in [#1](https://github.com/awesome-humans/kubernetes/pull/1). The `protect-main` ruleset requires its checks.
2. **Go checks.** Port them from `rust`'s `xtask/`, in two pull requests. They passed while `opinions/`, `templates/`, and `skills/` didn't exist, and phase 6 ended that.
   - **The validators:** `validate-metadata`, `validate-sources`, and `validate-readme-index`, with their documentation. Done in [#3](https://github.com/awesome-humans/kubernetes/pull/3).
   - **The diagrams and `build-site`:** done in [#4](https://github.com/awesome-humans/kubernetes/pull/4). It restores the README's diagrams, `agents/site.md`, the diagram rule in `agents/maintaining.md`, and the diagrams and site build in `REVIEW.md`.

   `validate-template-order` and `build-templates` aren't ported, because they check TOML and Cargo files. Phase 6's template checks replaced them.

3. **Roster.** Add [AWESOME-HUMANS.md](AWESOME-HUMANS.md), vet each candidate, and name the references: done in [#5](https://github.com/awesome-humans/kubernetes/pull/5). Check every other ecosystem's Opted out section before admitting anyone.
4. **Skills.** Copy and adapt them, and allow a comparison in each rule that asks for one recommendation. Record the differences with `just skills-drift --update` in `website`.
   - **The seven maintenance skills and the skills check:** done in [#7](https://github.com/awesome-humans/kubernetes/pull/7).
   - **The release watch and the harvest reminder:** done in [#6](https://github.com/awesome-humans/kubernetes/pull/6).
   - **The version refresh skill, `follow-opinions`, `research-topic`, and `review-project`:** done in [#9](https://github.com/awesome-humans/kubernetes/pull/9).
5. **Join the site as `soon`.** While the status was `soon`, only a preview of a pull request here built the pages.
   - **The registration:** done in [website#277](https://github.com/awesome-humans/website/pull/277).
   - **The preview and dispatch workflows:** done in [#10](https://github.com/awesome-humans/kubernetes/pull/10).
6. **First opinion.** Research and resolve Security, with one Deployment template.
   - **The opinion and the template:** done in [#15](https://github.com/awesome-humans/kubernetes/pull/15), except for the comparison of external secret stores that [research/security.md](research/security.md) holds.
   - **The checks:** done in [#16](https://github.com/awesome-humans/kubernetes/pull/16). They fail on a missing directory again, and [agents/checks.md](agents/checks.md#template-checks) describes the new template checks.
   - **The harvest reminder:** done. It runs monthly.
   - **Go live:** done in [website#284](https://github.com/awesome-humans/website/pull/284). It set the status to `live`, and published the three project skills.
   - **The skill links:** done in [#18](https://github.com/awesome-humans/kubernetes/pull/18). The three project skills link `llms.txt`, and `research-topic` gives the research index's address in backticks, because the site has no such page when no topic is saved.
7. **Next: the other app topics,** at most two open at a time. Configuration compares Helm and Kustomize, says when each one fits if a citable source supports it, and decides whether a chart template follows.
   - **Workloads:** done, in [opinions/workloads.md](opinions/workloads.md) and the Deployment template.
8. **The cluster topics.** Check their sources again, then write them, starting with upgrades.
   - **External secret stores:** compare the tools that connect one to a cluster, from the comparison that [research/security.md](research/security.md#external-secret-stores) holds.
9. **Hold the checks to their style guides,** and delete this plan once the last topic is resolved.
