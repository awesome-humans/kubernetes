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

Every resource records when it was last reviewed against its sources. [agents/metadata.md](agents/metadata.md) defines the fields.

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
├── justfile                  ← every local and CI entry point: run just to list them
└── agents/                   ← on-demand agent instructions that AGENTS.md indexes
```

## Acknowledgement

Agents build and maintain this project, so the [usual disclaimers](https://awesome-humans.net/credits/#disclaimer) apply. It wouldn't exist without the people whose writing it draws on. Thank you to all of these awesome humans, and to everyone who supports them.

## Licence

[Apache License 2.0](LICENSE).
