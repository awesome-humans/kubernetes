# Checks: formatting, linting, scripts, links

## Formatting and linting

- Markdown follows GFM and markdownlint, configured in `.markdownlint-cli2.jsonc`. The configuration uses the defaults minus one rule that conflicts with the prose style, and records why.
- Spelling follows cspell, configured in `cspell.jsonc` with the `en-AU` dictionary from the `@cspell/dict-en-au` package, the `k8s` dictionary, and the repository's own word list in `cspell.words.txt`. The dictionaries cspell enables by default accept American spellings because API names use them, such as `Color`, so the configuration flags them in Markdown prose. Editors with a cspell extension read the same configuration.
- Run `just format` to format, and `just check` to check formatting, lint, and spelling together. Each check also has its own recipe: `just format-check`, `just lint`, and `just spell`. The recipes run the scripts in `package.json`, which use the versions pinned there. Don't run `npx prettier`, `npx markdownlint-cli2`, or `npx cspell` directly, because they resolve the latest version.
- `just lint` also audits the workflows for security problems with zizmor. It runs through `uvx` at the version `.github/requirements.txt` pins, so it needs uv. Without a GitHub token, zizmor skips its online audits and says so. CI passes `github.token` as `GH_TOKEN`.
- Run `just verify` before you open a pull request. It runs every offline check CI runs.
- Prettier formats Markdown and the JSON, JSONC, and YAML configuration, and reads `.editorconfig`, so the formatter and your editor agree. `.prettierignore` records one exception: `package-lock.json` is machine-written, and gating it on formatting would fail a build that nobody can fix by editing. TOML isn't formatted, because Prettier has no built-in TOML parser.

## Scripts

- The `justfile` is every local and CI entry point. Each check has a recipe, and CI calls the recipes, never `npm` directly. `just` with no arguments lists them.
- The content checks will be written in Go, in phase 2 of [PLAN.md](../PLAN.md). Go is only what the checks are written in, so this repository has no Go opinions. The checks follow [Effective Go](https://go.dev/doc/effective_go), the rest of go.dev's documentation, and [Google's Go Style Guide](https://google.github.io/styleguide/go/).

## Links

The `Markdown` workflow's `links` job runs `just links`, which checks links with `lychee.toml`, on every pull request and weekly. A broken link **blocks the pull request**, because a dead citation is a content defect. If a third-party host is down, re-run the job after it recovers. Never merge past a failed link check.
