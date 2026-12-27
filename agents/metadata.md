# Metadata

Resources under `opinions/`, `templates/`, and `research/` each record `targets`, `last-reviewed`, and `sources`, in the syntax their file format allows.

**`opinions/` and `research/` use YAML frontmatter:**

```yaml
---
targets: [kubernetes-1.38]
last-reviewed: 2026-12-27 # last time content was verified against sources
sources: [kubernetes-blog, kubernetes-docs] # ids from AWESOME-HUMANS.md, sorted
---
```

A `research/` topic has no status field. Promoting or discarding a topic deletes it, so a topic on disk is unresolved by definition, and a status could only ever read `open`. For details, see the [`stage-research`](../skills/stage-research/SKILL.md) and [`resolve-research`](../skills/resolve-research/SKILL.md) skills.

**`templates/` use a first-line comment header.** In a YAML file, a `---` line starts a new document, so a tool would read frontmatter as a manifest of its own. The same fields go in a `#` comment instead, separated by pipes after a fixed marker:

```yaml
# awesome-humans/kubernetes template | targets: kubernetes-1.38 | last-reviewed: 2026-12-27 | sources: kubernetes-docs
```

Rules:

- **Update `last-reviewed` only after you verify the content against its sources.** The date covers the whole file:
  - **An existing file:** Set today's date only when this change checked every sourced claim in it. If you checked only the claims you changed, or added only a house block, leave the date as it is.
  - **A new file:** Use the date its claims were checked. That's today's date, or the topic's `last-reviewed` date when you promote a research topic without checking its claims again. For several topics, use the earliest date.
- **Use `sources` IDs that exist in `AWESOME-HUMANS.md`,** either in the roster tables or as a house profile's reserved `house:<profile>` ID.
  - The `**Discovery-only.**` and `**Corroborate.**` markings go in a source's section under `## Source notes`, not in its table row.
  - In `opinions/` and `templates/`, the source must also be citable. A watch-list source or a `**Discovery-only.**` source is rejected.
  - A file whose citable sources are all marked `**Corroborate.**` is rejected too, because an unmarked source has to stand beside them.
  - `research/` is exempt: a topic can cite unvetted material if the text flags it. For details, see the `stage-research` skill.
- **Sort `sources` by ID in ordinal order, with `house:<profile>` sorted like any other ID.** Write `[house:simon-mckenna, kubernetes-blog, kubernetes-docs]`. The rule applies in all three directories and to both syntaxes.
- **Write dates in ISO 8601 (`YYYY-MM-DD`), in UTC.** Always use absolute dates, never relative ones. To get today's date, run `date -u +%F`. CI, GitHub, and the site build run in UTC, as [awesome-humans/website: Writing style](https://github.com/awesome-humans/website/blob/main/pages/conventions/writing-style.md) describes.
- **A JSON template is exempt from the header,** because JSON has no comment syntax. Prefer YAML for a template, so it can have one.
- **`skills/` are deliberately exempt.** The [Agent Skills specification](https://agentskills.io/specification) defines their frontmatter, they're procedures and not reference material, and nothing reads a date from them. Use `git log` to see when a skill last changed.

`just validate-metadata` checks the fields, dates, and order, and `just validate-sources` checks each ID against the roster.
