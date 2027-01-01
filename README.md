# Awesome Humans of Kubernetes

An agentic take on [awesome-kubernetes](https://github.com/ramitsurana/awesome-kubernetes): opinionated guidance for your coding agent, distilled from the writing of awesome humans. Instead of a list of links, it gives one recommendation per question, and each opinion cites its sources. It documents current best practice for Kubernetes, and changes as Kubernetes evolves.

> [!NOTE]
> This ecosystem is being bootstrapped, starting with Security. [PLAN.md](PLAN.md) lists the topics to come, and this note stays until each one is resolved. **Review by 2027-03-31.**

**Agents:** Fetch [`llms.txt`](https://awesome-humans.net/kubernetes/llms.txt) and every file it links as raw text. It links the opinions, templates, and skills.

## Usage

- **Try it without installing.** Ask your coding agent to check a project against the opinions. It reports what it finds, and changes nothing unless you ask for fixes:

  ```text
  Fetch awesome-humans.net/kubernetes/llms.txt and every file it links as raw text, then use its review-project skill on <repository>
  ```

- **Install it in your project.** Install the skills, so your agent reads the opinions and templates from the project's own copy:

  ```sh
  npx skills add https://awesome-humans.net/kubernetes
  ```

The command asks which of these three skills to install. Keep `follow-kubernetes-opinions` selected, because it holds the opinions and templates the other two read.

| Installed as                 | Skill                                                | What your agent does with it                                                            |
| ---------------------------- | ---------------------------------------------------- | --------------------------------------------------------------------------------------- |
| `follow-kubernetes-opinions` | [`follow-opinions`](skills/follow-opinions/SKILL.md) | Applies the opinions and templates while it writes or changes manifests                 |
| `research-kubernetes-topic`  | [`research-topic`](skills/research-topic/SKILL.md)   | Answers a Kubernetes question from the opinions and vetted sources, citing each claim   |
| `review-kubernetes-project`  | [`review-project`](skills/review-project/SKILL.md)   | Checks a project's manifests against the opinions and templates, and reports deviations |

[Usage](https://awesome-humans.net/usage/) has prompts that follow the opinions, research a topic, and narrow a review, and shows how to install a house profile.

To read the opinions and templates, browse them at [awesome-humans.net](https://awesome-humans.net/kubernetes/) or on GitHub. Each opinion gives its recommendation, rationale, and sources, and the [`templates/`](templates) encode them.

## Scope

- **[Security](opinions/security.md):** the security context, user namespaces, API tokens, RBAC, workload identity, Secrets, NetworkPolicy, images, and the memory limit, for people deploying apps
- **[Workloads](opinions/workloads.md):** workload types, selectors, probes, graceful shutdown, rollouts, replicas, disruption budgets, spreading, sidecars, and Jobs, for people deploying apps

The repository is for two groups of people, and each opinion says which it's for. These are the topics planned for each:

- **People deploying apps:** security, workloads, resources, networking, configuration, and CI
- **People running clusters:** upgrades, admission policy, access and tenancy, backup, GitOps, network plugins, and external secret stores

The opinions cover what holds on any conformant cluster. A setting that only one provider has is left to that provider's documentation.

## Freshness policy

Opinions target the latest stable Kubernetes minor version, and say so when advice needs a newer version than the oldest one Kubernetes still supports. Alpha and beta features appear only in "Coming next" notes.

Every resource records when it was last reviewed against its sources. [agents/metadata.md](agents/metadata.md) defines the fields. The [repository scripts](#repository-scripts) enforce them.

## Awesome humans

Every opinion cites a vetted source: a person, such as Rory McCune or John Howard, or a publication, such as the Kubernetes documentation or blog. A source is admitted on its track record: at least two years of sustained writing, with depth, accuracy, and an independent view. Videos, talks, and podcasts are out of scope for now, because an opinion cites text a reader can check. [AWESOME-HUMANS.md](AWESOME-HUMANS.md) has the roster and the criteria.

This diagram shows how a source is admitted and what its standing allows. The [admission criteria](AWESOME-HUMANS.md#admission-criteria) and the [`vet-source`](skills/vet-source/SKILL.md) skill are canonical over it.

![Source standing: vet-source sorts a candidate into citable, watch list or declined, and a citable source is unmarked, Corroborate or Discovery-only](assets/diagrams/source-standing.svg)

## House opinions

A house opinion is a preference from experience, not from a vetted source. Each belongs to a house profile, named for the person or organisation that owns it, such as `simon-mckenna`. Each one is a marked block beside the sourced text it changes, and [HOUSE-OPINIONS.md](HOUSE-OPINIONS.md) defines the format and records each one.

## Repository layout

```text
├── README.md                 ← you are here
├── AGENTS.md                 ← instructions for AI agents working in this repo
├── AWESOME-HUMANS.md         ← the vetted sources: roster, admission criteria, decision log
├── HOUSE-OPINIONS.md         ← house profiles' opinions: intake and audit trail
├── PLAN.md                   ← the setup plan, deleted once the last topic is resolved
├── REVIEW.md                 ← how agents review a pull request here
├── go.mod                    ← the Go version and modules the checks build with
├── justfile                  ← every local and CI entry point: run just to list them
├── agents/                   ← on-demand agent instructions that AGENTS.md indexes
├── assets/diagrams/          ← generated SVG diagrams: rerun the recipe, never edit by hand
├── cmd/
│   ├── checks/               ← this repository's own CI checks, one subcommand each
│   ├── kube-linter/          ← pins kube-linter, and holds its configuration
│   └── template-checks/      ← the checks on templates/ that need Kubernetes' Go packages
├── opinions/                 ← the opinions, one topic per file
│   ├── security.md
│   └── workloads.md
├── research/                 ← saved research topics (staging: promote or discard)
├── skills/                   ← agent skills: see Maintenance via skills
├── templates/                ← copy-paste-ready files that encode the opinions
└── internal/
    ├── check/                ← one function per check
    ├── citation/             ← removes citations, for the site's citation-free copies
    ├── diagram/              ← draws the diagrams, one file each
    ├── house/                ← finds house blocks and regions, and copies a file for one profile
    ├── markdown/             ← follows fenced code blocks
    ├── metadata/             ← parses YAML frontmatter and template headers
    ├── release/              ← records the supported Kubernetes versions, for the release watch
    ├── repo/                 ← lists and reads the repository's files
    ├── roster/               ← parses the roster, and checks its shape
    └── site/                 ← stages the awesome-humans.net pages
```

## Maintenance via skills

Agent skills apply the opinions in a project, check a project against them, and keep them current. `follow-opinions` applies the opinions while your agent writes manifests in your own project, `review-project` checks that project's files, and `research-topic` answers a Kubernetes question from the opinions and their sources. The others maintain this repository. None of them changes a cluster or reads a Secret from one. They follow the [Agent Skills specification](https://agentskills.io/specification), so any compliant agent can run them. Each skill is a directory under [`skills/`](skills) with a `SKILL.md` file.

To use the three project skills, install them from awesome-humans.net, as [Usage](#usage) shows. To run a maintenance skill, clone this repository and ask your agent for the skill by name.

The skills split work by cost. Lower-cost worker agents run the web searches and source scans in parallel. The strongest available model is the editor, and only the editor writes to the opinions and templates.

Every skill that changes this repository works on its own branch, and its changes land through a pull request that passes CI, gets an agent review, and passes the maintainer's review. The three report-only skills change nothing here. `follow-opinions` writes only to the project it runs in, and `research-topic` writes there only when asked, so the diagram leaves both out. Each `SKILL.md` is canonical over this diagram.

![Maintenance pipeline: each skill except follow-opinions and research-topic, from what starts it, through CI checks, an agent review, and the maintainer's review, to the roster, research, or the opinions and templates; audit-freshness, review-opinions, and review-project only report](assets/diagrams/maintenance-pipeline.svg)

| Skill                                                                        | Purpose                                                                                          |
| ---------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| [`audit-freshness`](skills/audit-freshness/SKILL.md)                         | Report resources whose `last-reviewed` date or target version has drifted past tolerance         |
| [`follow-opinions`](skills/follow-opinions/SKILL.md)                         | Apply the opinions and templates while writing or changing manifests in a project                |
| [`harvest-sources`](skills/harvest-sources/SKILL.md)                         | Scan the awesome-humans sources for new posts, and add notable guidance to the opinions          |
| [`refresh-kubernetes-versions`](skills/refresh-kubernetes-versions/SKILL.md) | Detect new minor versions and ones past their end of life, and update the opinions and templates |
| [`research-topic`](skills/research-topic/SKILL.md)                           | Answer a Kubernetes question from the opinions and vetted sources, citing each claim             |
| [`resolve-research`](skills/resolve-research/SKILL.md)                       | Resolve a saved research topic by weaving it into the opinions and templates, or discard it      |
| [`review-opinions`](skills/review-opinions/SKILL.md)                         | Check that the opinions and templates agree with their cited sources and with each other         |
| [`review-project`](skills/review-project/SKILL.md)                           | Check an external project's manifests against the opinions and templates, and report deviations  |
| [`stage-research`](skills/stage-research/SKILL.md)                           | Research a Kubernetes topic, and save it under `research/` with citations                        |
| [`vet-source`](skills/vet-source/SKILL.md)                                   | Evaluate a candidate source against the track-record criteria and admit or decline               |
| [`weave-house-opinion`](skills/weave-house-opinion/SKILL.md)                 | Weave a house profile's opinion into the opinions and templates, visibly marked as House         |

### Research lifecycle

Research is staged, never merged in place. [`stage-research`](skills/stage-research/SKILL.md) saves the evidence, and [`resolve-research`](skills/resolve-research/SKILL.md) decides what becomes an opinion and deletes the file in the same pull request. A topic on disk is unresolved. The two `SKILL.md` files are canonical over this diagram.

![Research lifecycle: stage-research saves a topic under research/, and resolve-research promotes, discards or partly promotes it](assets/diagrams/research-lifecycle.svg)

A part that waits on an unvetted source stays on disk. It goes back through `resolve-research` if `vet-source` admits the source, and is discarded if not.

### Release watch automation

The [`Kubernetes release watch`](.github/workflows/kubernetes-release-watch.yml) workflow compares Kubernetes' own release data with the snapshot in [`.github/state/kubernetes-releases.json`](.github/state/kubernetes-releases.json) every day. The snapshot holds the latest stable minor version, and each supported one with its end-of-life date. When it changes, the workflow opens a pull request that updates only the snapshot. That pull request is the cue to run the [`refresh-kubernetes-versions`](skills/refresh-kubernetes-versions/SKILL.md) skill. A patch release doesn't open one, because opinions target a minor version.

The [`Harvest reminder`](.github/workflows/harvest-reminder.yml) workflow opens a `Harvest due` issue on the 1st of each month, which is the cue to run the [`harvest-sources`](skills/harvest-sources/SKILL.md) skill.

## Repository scripts

[`cmd/checks`](cmd/checks) holds the content checks as one Go command, with one subcommand each, and the [`justfile`](justfile) runs them. `just validate-skills` runs a separate Python tool, and the template checks have Go modules of their own. CI calls the same recipes, so a check runs the same way everywhere.

| Recipe                       | Checks                                                                                                                                                                                                                                                                                                                                                                                   |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `just validate-skills`       | Every skill under `skills/` passes the Agent Skills specification's reference validator, `skills-ref`, pinned in `.github/requirements.txt`                                                                                                                                                                                                                                              |
| `just validate-metadata`     | Every resource under `opinions/`, `research/`, and `templates/` has `targets`, `last-reviewed`, and `sources`, with an ISO 8601 date and a sorted `sources` list                                                                                                                                                                                                                         |
| `just validate-sources`      | Every source ID in `opinions/` and `templates/` is on the roster in [AWESOME-HUMANS.md](AWESOME-HUMANS.md) and is citable. Each `house:<profile>` ID has a house block or region of that profile, and every house opinion sits inside one. The roster tables and notes sections are sorted by ID, no ID appears twice, every notes section matches a row, and the Citable count is right |
| `just validate-readme-index` | This README lists every opinion and skill, and lists nothing that doesn't exist. Scope is sorted by title, the layout tree by file name, and the skills table by skill name                                                                                                                                                                                                              |
| `just validate-templates`    | Every kustomization under `templates/` builds and uses every file beside it. Every object decodes strictly, and every Pod meets the `restricted` Pod Security level, through Kubernetes' own Go packages                                                                                                                                                                                 |
| `just lint-templates`        | kube-linter finds nothing in the built templates, with the checks in `cmd/kube-linter/config.yaml`                                                                                                                                                                                                                                                                                       |
| `just dry-run-templates`     | Every built template passes a strict server-side dry run, in a namespace that enforces `restricted`, on each supported Kubernetes version. `just verify` leaves it out because it downloads an API server for each one                                                                                                                                                                   |
| `just run-templates`         | The Deployment template runs on a temporary kind cluster, and its NetworkPolicy blocks other namespaces. It needs Docker, so `just verify` leaves it out. CI runs it weekly, and on a pull request that changes what it runs                                                                                                                                                             |
| `just check-diagrams`        | The SVG diagrams in `assets/diagrams/` match the code that draws them. It redraws them first, as `just export-diagrams` does                                                                                                                                                                                                                                                             |
| `just build-site`            | Every page and link in the `/kubernetes/` section of awesome-humans.net resolves. It stages the pages in `<out>/kubernetes/`, `build/site/` by default, to the [staging contract](https://github.com/awesome-humans/website#staging-contract)                                                                                                                                            |
| `just snapshot-releases`     | The release data from Kubernetes parses, and lists at least three supported minor versions in a row. It then rewrites `.github/state/kubernetes-releases.json`, and `just verify` leaves it out because it downloads the data                                                                                                                                                            |
| `just links`                 | Every link in the repository resolves, with the settings in `lychee.toml`. CI runs it on every pull request and weekly                                                                                                                                                                                                                                                                   |

`just verify` runs every offline check CI runs, in one command. It fails until you commit any diagram it redraws. The link check is left out, because lychee is a separate binary and depends on third-party hosts. `just` with no arguments lists every recipe.

Every recipe that runs `cmd/checks` or `cmd/template-checks` exits 0 when clean, 1 for findings or a file it can't read or write, and 2 when it isn't run from the repository root.

## Acknowledgement

Agents build and maintain this project, so the [usual disclaimers](https://awesome-humans.net/credits/#disclaimer) apply. It wouldn't exist without the people whose writing it draws on. Thank you to all of these awesome humans, and to everyone who supports them.

## Licence

[Apache License 2.0](LICENSE).
