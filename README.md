# Awesome Humans of Kubernetes

An agentic take on [awesome-kubernetes](https://github.com/ramitsurana/awesome-kubernetes): opinionated guidance for your coding agent, distilled from the writing of awesome humans. Instead of a list of links, it gives one recommendation per question, and each opinion cites its sources. It documents current best practice for Kubernetes, and changes as Kubernetes evolves.

**This repository is being set up, and has no opinions yet.** [PLAN.md](PLAN.md) has the topics and the phases.

## Scope

It's for two groups of people, and each opinion says which it's for:

- **People deploying apps:** security, workloads, resources, networking, configuration, and CI
- **People running clusters:** upgrades, admission policy, access and tenancy, backup, GitOps, and network plugins

It covers what holds on any conformant cluster. A setting that only one provider has is left to that provider's documentation.

## Freshness policy

Opinions target the latest stable Kubernetes minor version, and say so when advice needs a newer version than the oldest one Kubernetes still supports. Alpha and beta features appear only in "Coming next" notes.

Every resource records when it was last reviewed against its sources. [agents/metadata.md](agents/metadata.md) defines the fields. The [repository scripts](#repository-scripts) enforce them.

## Awesome humans

Every opinion will cite a vetted source: a person or a publication. A source is admitted on its track record: at least two years of sustained writing, with depth, accuracy, and an independent view. Videos, talks, and podcasts are out of scope for now, because an opinion cites text a reader can check. [Admission criteria](https://github.com/awesome-humans/website/blob/main/pages/conventions/admission-criteria.md) has the details.

## House opinions

A house opinion is a preference from experience, not from a vetted source. Each belongs to a house profile, named for the person or organisation that owns it, such as `simon-mckenna`. Each one is a marked block beside the sourced text it changes, and [HOUSE-OPINIONS.md](HOUSE-OPINIONS.md) defines the format and records each one.

## Repository layout

```text
├── README.md                 ← you are here
├── AGENTS.md                 ← instructions for AI agents working in this repo
├── HOUSE-OPINIONS.md         ← house profiles' opinions: intake and audit trail
├── PLAN.md                   ← the setup plan, deleted once the last topic is resolved
├── REVIEW.md                 ← how agents review a pull request here
├── go.mod                    ← the Go version and modules the checks build with
├── justfile                  ← every local and CI entry point: run just to list them
├── agents/                   ← on-demand agent instructions that AGENTS.md indexes
├── cmd/checks/               ← this repository's own CI checks, one subcommand each
└── internal/
    ├── check/                ← one function per check
    ├── house/                ← finds house blocks and regions
    ├── metadata/             ← parses YAML frontmatter and template headers
    ├── repo/                 ← lists and reads the repository's files
    └── roster/               ← parses the roster, and checks its shape
```

## Repository scripts

[`cmd/checks`](cmd/checks) holds the pull request checks as one Go command, with one subcommand each, and the [`justfile`](justfile) runs them. CI calls the same recipes, so a check runs the same way everywhere.

| Recipe                       | Checks                                                                                                                                                                                                                                                                                                                                                                |
| ---------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `just validate-metadata`     | Every resource under `opinions/`, `research/`, and `templates/` has `targets`, `last-reviewed`, and `sources`, with an ISO 8601 date and a sorted `sources` list                                                                                                                                                                                                      |
| `just validate-sources`      | Every source ID in `opinions/` and `templates/` is on the roster in `AWESOME-HUMANS.md` and is citable. Each `house:<profile>` ID has a house block or region of that profile, and every house opinion sits inside one. The roster tables and notes sections are sorted by ID, no ID appears twice, every notes section matches a row, and the Citable count is right |
| `just validate-readme-index` | This README lists every opinion and skill, and lists nothing that doesn't exist. Scope is sorted by title, the layout tree by file name, and the skills table by skill name                                                                                                                                                                                           |
| `just links`                 | Every link in the repository resolves, with the settings in `lychee.toml`. CI runs it on every pull request and weekly                                                                                                                                                                                                                                                |

`just verify` runs every offline check CI runs, in one command. The link check is left out, because lychee is a separate binary and depends on third-party hosts. `just` with no arguments lists every recipe.

Every content check exits 0 when clean, 1 for findings, and 2 when it isn't run from the repository root.

## Acknowledgement

Agents build and maintain this project, so the [usual disclaimers](https://awesome-humans.net/credits/#disclaimer) apply. It wouldn't exist without the people whose writing it draws on. Thank you to all of these awesome humans, and to everyone who supports them.

## Licence

[Apache License 2.0](LICENSE).
